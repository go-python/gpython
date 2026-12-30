// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hashing and identity of values

package py

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"math"
	"math/big"
	"math/bits"
	"reflect"
	"strconv"
)

// Keys of the Go map in a Dict. Values that are equal in Python have the same key,
// such as 1, 1.0 and True.
type (
	bigKey   string
	bytesKey string
	tupleKey string

	// looseKey is the hash of a value that can have the same key as a value that is
	// not equal to it, such as an instance with its own __hash__. The Dict compares those.
	looseKey int64
)

const (
	// maxKeySize limits the bytes of the key of a tuple.
	maxKeySize = 1 << 22

	// maxHash limits the values in one key. Tuples can contain the same tuple many
	// times on many levels, so a small script can ask for an endless calculation.
	maxHash = 1 << 20

	hashModulus = 1<<61 - 1
	hashInf     = 314159
)

func init() {
	ObjectType.Dict["__hash__"] = MustNewMethod("__hash__", func(self Object) (Object, error) {
		if classOf(self) != nil {
			return Int(identityHash(self)), nil
		}
		hash, err := Hash(self)
		return Int(hash), err
	}, 0, "Return hash(self).")
	for _, t := range []*Type{ListType, SetType, DictType} {
		t.Dict["__hash__"] = None
	}
}

func unhashable(v Object) error {
	return ExceptionNewf(TypeError, "unhashable type: '%s'", v.Type().Name)
}

// classOf returns the class of an instance of a class of a script, or of an
// exception. It returns nil for other values.
func classOf(v Object) *Type {
	switch x := v.(type) {
	case *Type:
		if x.IsInstance() {
			return x.Type()
		}
	case *Exception:
		return x.Base
	}
	return nil
}

func identityHash(v Object) int64 {
	hash := int64(ID(v) >> 4)
	if hash == -1 {
		return -2
	}
	return hash
}

// ownHash calls the __hash__ of the class of an instance. It returns false when
// the class does not have one, then the instance is only equal to itself.
func ownHash(v Object) (int64, bool, error) {
	class := classOf(v)
	if class == nil {
		return 0, false, nil
	}
	fn := class.Lookup("__hash__")
	if fn == nil || fn == ObjectType.Dict["__hash__"] {
		return 0, false, nil
	}
	if fn == None {
		return 0, false, unhashable(v)
	}
	res, _, err := TypeCall0(v, "__hash__")
	if err != nil {
		return 0, false, err
	}
	switch res.(type) {
	case Int, Bool, *BigInt:
		hash, err := Hash(res)
		return hash, true, err
	}
	return 0, false, ExceptionNewf(TypeError, "__hash__ method should return an integer")
}

type hasher struct {
	depth, count int
}

func (h *hasher) enter() error {
	h.count++
	if h.depth > DefaultMaxDepth || h.count > maxHash {
		return tooDeep()
	}
	h.depth++
	return nil
}

// hashKey returns the key of a value, or a TypeError when it can not be hashed.
func hashKey(v Object) (interface{}, error) { return new(hasher).key(v) }

func (h *hasher) key(v Object) (interface{}, error) {
	if err := h.enter(); err != nil {
		return nil, err
	}
	defer func() { h.depth-- }()

	switch x := v.(type) {
	case String, Int:
		return x, nil
	case Bool:
		if x {
			return Int(1), nil
		}
		return Int(0), nil
	case Float:
		if x > -1<<63 && x < 1<<63 && Float(Int(x)) == x {
			return Int(x), nil
		}
		if f := float64(x); f == math.Trunc(f) && !math.IsInf(f, 0) {
			whole, _ := big.NewFloat(f).Int(nil)
			return bigKey(whole.String()), nil
		}
		return x, nil
	case Complex:
		if imag(x) == 0 {
			return h.key(Float(real(x)))
		}
		return x, nil
	case *BigInt:
		if i := (*big.Int)(x); i.IsInt64() {
			return Int(i.Int64()), nil
		}
		return bigKey((*big.Int)(x).String()), nil
	case Bytes:
		return bytesKey(x), nil
	case *FrozenSet:
		hash, err := h.hash(x)
		return looseKey(hash), err
	case Tuple:
		var out bytes.Buffer
		loose := false
		for _, item := range x {
			key, err := h.key(item)
			if err != nil {
				return nil, err
			}
			if _, ok := key.(looseKey); ok {
				loose = true
			}
			text := fmt.Sprintf("%T:", key)
			if reflect.TypeOf(key).Kind() == reflect.Ptr {
				text += fmt.Sprintf("%p", key)
			} else {
				text += fmt.Sprintf("%#v", key)
			}
			// The length keeps ("a", "b") apart from a text that looks like it.
			out.WriteString(strconv.Itoa(len(text)))
			out.WriteByte(' ')
			out.WriteString(text)
			if out.Len() > maxKeySize {
				return nil, ExceptionNewf(MemoryError, "tuple is too large for a key")
			}
		}
		if loose {
			return looseKey(hashBytes(out.Bytes())), nil
		}
		return tupleKey(out.String()), nil
	case *List, *Set, Mapping:
		return nil, unhashable(v)
	}
	if hash, ok, err := ownHash(v); ok || err != nil {
		return looseKey(hash), err
	}
	if !reflect.TypeOf(v).Comparable() {
		return nil, unhashable(v)
	}
	return v, nil
}

// Hash returns the hash of a value. Values that are equal have the same hash.
// The hash of a number and of a tuple of numbers is the same as in CPython.
func Hash(v Object) (int64, error) { return new(hasher).hash(v) }

func (h *hasher) hash(v Object) (int64, error) {
	if err := h.enter(); err != nil {
		return 0, err
	}
	defer func() { h.depth-- }()

	hash, err := h.anyHash(v)
	if hash == -1 {
		hash = -2 // as in CPython, where -1 is an error
	}
	return hash, err
}

func (h *hasher) anyHash(v Object) (int64, error) {
	switch x := v.(type) {
	case Bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case Int:
		return int64(x) % hashModulus, nil
	case *BigInt:
		return new(big.Int).Rem((*big.Int)(x), big.NewInt(hashModulus)).Int64(), nil
	case Float:
		return hashFloat(float64(x)), nil
	case Complex:
		return hashFloat(real(x)) + 1000003*hashFloat(imag(x)), nil
	case String:
		return hashBytes([]byte(x)), nil
	case Bytes:
		return hashBytes(x), nil
	case Tuple:
		const prime1, prime2, prime5 = 11400714785074694791, 14029467366897019727, 2870177450012600261
		acc := uint64(prime5)
		for _, item := range x {
			lane, err := h.hash(item)
			if err != nil {
				return 0, err
			}
			acc = bits.RotateLeft64(acc+uint64(lane)*prime2, 31) * prime1
		}
		acc += uint64(len(x)) ^ (prime5 ^ 3527539)
		if acc == math.MaxUint64 {
			return 1546275796, nil
		}
		return int64(acc), nil
	case *FrozenSet:
		if x.hash != nil {
			return *x.hash, nil
		}
		hash := uint64(1927868237) * uint64(x.dict.Len()+1)
		for _, item := range x.dict.Keys() {
			n, err := h.hash(item)
			if err != nil {
				return 0, err
			}
			// The order of the values does not matter.
			hash ^= (uint64(n) ^ 89869747 ^ uint64(n)<<16) * 3644798167
		}
		result := int64(hash)
		x.hash = &result
		return result, nil
	case *List, *Set, Mapping:
		return 0, unhashable(v)
	}
	if hash, ok, err := ownHash(v); ok || err != nil {
		return hash, err
	}
	return identityHash(v), nil
}

func hashBytes(text []byte) int64 {
	sum := fnv.New64a()
	_, _ = sum.Write(text)
	return int64(sum.Sum64())
}

// hashFloat gives the same number as the hash of an int with the same value.
func hashFloat(v float64) int64 {
	switch {
	case math.IsNaN(v):
		return 0
	case math.IsInf(v, 1):
		return hashInf
	case math.IsInf(v, -1):
		return -hashInf
	}
	m, e := math.Frexp(v)
	sign := int64(1)
	if m < 0 {
		sign, m = -1, -m
	}
	x := uint64(0)
	for m != 0 {
		x = (x<<28)&hashModulus | x>>(61-28)
		m *= 1 << 28
		e -= 28
		y := uint64(m)
		m -= float64(y)
		x += y
		if x >= hashModulus {
			x -= hashModulus
		}
	}
	if e %= 61; e < 0 {
		e += 61
	}
	x = (x<<e)&hashModulus | x>>(61-e)
	return int64(x) * sign
}

// ID returns a number for the identity of a value: a is b when they have the same one.
// It is only unique as long as the value exists.
func ID(v Object) uint64 {
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Ptr, reflect.Map:
		return uint64(value.Pointer())
	case reflect.Slice:
		if value.Len() > 0 {
			return uint64(value.Pointer())
		}
	}
	// Numbers and texts do not have an address. An address is even, so this can not be one.
	sum := fnv.New64a()
	fmt.Fprintf(sum, "%T:", v)
	switch x := v.(type) {
	case String:
		_, _ = sum.Write([]byte(x))
	case Float:
		fmt.Fprintf(sum, "%x", math.Float64bits(float64(x)))
	default:
		fmt.Fprintf(sum, "%#v", v)
	}
	return sum.Sum64()>>2 | 1
}
