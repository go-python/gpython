// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Methods of int, which bool has too

package py

import (
	"math/big"
	"math/bits"
	"slices"
)

func bigOf(v Object) (*big.Int, error) {
	switch x := v.(type) {
	case Bool:
		if x {
			return big.NewInt(1), nil
		}
		return new(big.Int), nil
	case Int:
		return big.NewInt(int64(x)), nil
	case *BigInt:
		return (*big.Int)(x), nil
	}
	return nil, ExceptionNewf(TypeError, "descriptor requires a 'int' object but received a '%s'", v.Type().Name)
}

// byteOrder reports whether the bytes start with the lowest one.
func byteOrder(order Object) (bool, error) {
	switch order {
	case String("little"):
		return true, nil
	case String("big"):
		return false, nil
	}
	return false, ExceptionNewf(ValueError, "byteorder must be either 'little' or 'big'")
}

func intToBytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var length, order, signed Object = Int(1), String("big"), False
	if err := ParseTupleAndKeywords(args, kwargs, "|OO$O:to_bytes", []string{"length", "byteorder", "signed"}, &length, &order, &signed); err != nil {
		return nil, err
	}
	value, err := bigOf(self)
	if err != nil {
		return nil, err
	}
	size, err := IndexInt(length)
	if err != nil {
		return nil, err
	}
	if size < 0 {
		return nil, ExceptionNewf(ValueError, "length argument must be non-negative")
	}
	if size > maxReprSize {
		return nil, ExceptionNewf(MemoryError, "length is too large")
	}
	little, err := byteOrder(order)
	if err != nil {
		return nil, err
	}
	withSign, err := ObjectIsTrue(signed)
	if err != nil {
		return nil, err
	}
	needed := value.BitLen()
	if withSign {
		if value.Sign() < 0 {
			// -128 needs as many bits as 127
			needed = new(big.Int).Not(value).BitLen()
		}
		needed++
	} else if value.Sign() < 0 {
		return nil, ExceptionNewf(OverflowError, "can't convert negative int to unsigned")
	}
	if needed > size*8 && !(size == 0 && value.Sign() == 0) {
		return nil, ExceptionNewf(OverflowError, "int too big to convert")
	}
	if value.Sign() < 0 {
		value = new(big.Int).Add(value, new(big.Int).Lsh(big.NewInt(1), uint(size*8)))
	}
	out := value.FillBytes(make([]byte, size))
	if little {
		slices.Reverse(out)
	}
	return Bytes(out), nil
}

func intFromBytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var source, order, signed Object = nil, String("big"), False
	if err := ParseTupleAndKeywords(args, kwargs, "O|O$O:from_bytes", []string{"bytes", "byteorder", "signed"}, &source, &order, &signed); err != nil {
		return nil, err
	}
	data, err := BytesFromObject(source)
	if err != nil {
		return nil, err
	}
	little, err := byteOrder(order)
	if err != nil {
		return nil, err
	}
	withSign, err := ObjectIsTrue(signed)
	if err != nil {
		return nil, err
	}
	if little {
		data = slices.Clone(data)
		slices.Reverse(data)
	}
	value := new(big.Int).SetBytes(data)
	if withSign && len(data) > 0 && data[0] >= 0x80 {
		value.Sub(value, new(big.Int).Lsh(big.NewInt(1), uint(len(data)*8)))
	}
	return (*BigInt)(value).MaybeInt(), nil
}

func init() {
	method := func(name, doc string, fn func(value *big.Int) Object) {
		m := MustNewMethod(name, func(self Object) (Object, error) {
			value, err := bigOf(self)
			if err != nil {
				return nil, err
			}
			return fn(value), nil
		}, 0, doc)
		for _, t := range []*Type{IntType, BigIntType, BoolType} {
			t.Dict[name] = m
		}
	}
	number := func(value *big.Int) Object { return (*BigInt)(value).MaybeInt() }

	method("bit_length", "bit_length() -> the number of bits of the value without its sign", func(value *big.Int) Object {
		return Int(value.BitLen())
	})
	method("bit_count", "bit_count() -> the number of ones in the bits of the value without its sign", func(value *big.Int) Object {
		count := 0
		for _, word := range value.Bits() {
			count += bits.OnesCount(uint(word))
		}
		return Int(count)
	})
	method("conjugate", "conjugate() -> the value itself", number)
	method("is_integer", "is_integer() -> True", func(value *big.Int) Object { return True })
	method("as_integer_ratio", "as_integer_ratio() -> (value, 1)", func(value *big.Int) Object {
		return Tuple{number(value), Int(1)}
	})

	property := func(name string, fn func(value *big.Int) Object) {
		p := &Property{Fget: func(self Object) (Object, error) {
			value, err := bigOf(self)
			if err != nil {
				return nil, err
			}
			return fn(value), nil
		}}
		for _, t := range []*Type{IntType, BigIntType, BoolType} {
			t.Dict[name] = p
		}
	}
	property("real", number)
	property("numerator", number)
	property("imag", func(value *big.Int) Object { return Int(0) })
	property("denominator", func(value *big.Int) Object { return Int(1) })

	toBytes := MustNewMethod("to_bytes", intToBytes, 0, "to_bytes(length=1, byteorder='big', *, signed=False) -> the value as bytes")
	fromBytes := &ClassMethod{Callable: MustNewMethod("from_bytes", intFromBytes, 0, "from_bytes(bytes, byteorder='big', *, signed=False) -> the int of bytes")}
	for _, t := range []*Type{IntType, BigIntType, BoolType} {
		t.Dict["to_bytes"] = toBytes
		t.Dict["from_bytes"] = fromBytes
	}
}
