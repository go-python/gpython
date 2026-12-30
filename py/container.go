// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Printing, comparing and hashing of values that contain other values
//
// These do not use the vm, so they check themselves how deep they go. Without
// that, a list that contains itself exhausts the Go stack, which can not be recovered.

package py

import (
	"bytes"
	"fmt"
	"math/big"
	"reflect"
	"strconv"
)

// maxReprSize limits the bytes of a repr. A short script can make a list that
// contains the same list many times, on many levels.
const maxReprSize = 1 << 26

func tooDeep() error {
	return ExceptionNewf(RecursionError, "maximum recursion depth exceeded")
}

type reprWriter struct {
	out     bytes.Buffer
	parents []uintptr // the containers that are being written, 0 for a tuple
}

func containerRepr(v Object) (Object, error) {
	var w reprWriter
	if err := w.write(v); err != nil {
		return nil, err
	}
	return String(w.out.String()), nil
}

func (w *reprWriter) write(v Object) error {
	if len(w.parents) >= DefaultMaxDepth {
		return tooDeep()
	}
	if w.out.Len() > maxReprSize {
		return ExceptionNewf(MemoryError, "text is too long")
	}

	switch x := v.(type) {
	case Tuple:
		if len(x) == 1 {
			return w.items(0, "(", ",)", "", x)
		}
		return w.items(0, "(", ")", "", x)
	case *List:
		return w.items(reflect.ValueOf(x).Pointer(), "[", "]", "[...]", x.Items)
	case *Set:
		if x.dict.Len() == 0 {
			w.out.WriteString("set()")
			return nil
		}
		return w.items(reflect.ValueOf(x).Pointer(), "{", "}", "{...}", x.dict.Keys())
	case *FrozenSet:
		if x.dict.Len() == 0 {
			w.out.WriteString("frozenset()")
			return nil
		}
		return w.items(reflect.ValueOf(x).Pointer(), "frozenset({", "})", "frozenset({...})", x.dict.Keys())
	case Mapping:
		return w.mapping(x)
	}

	text, err := ReprAsString(v)
	if err != nil {
		return err
	}
	w.out.WriteString(text)
	return nil
}

// enter reports whether v is not being written already.
func (w *reprWriter) enter(pointer uintptr) bool {
	if pointer != 0 {
		for _, parent := range w.parents {
			if parent == pointer {
				return false
			}
		}
	}
	w.parents = append(w.parents, pointer)
	return true
}

func (w *reprWriter) leave() { w.parents = w.parents[:len(w.parents)-1] }

func (w *reprWriter) items(pointer uintptr, start, end, again string, items []Object) error {
	if !w.enter(pointer) {
		w.out.WriteString(again)
		return nil
	}
	defer w.leave()

	w.out.WriteString(start)
	for i, item := range items {
		if i != 0 {
			w.out.WriteString(", ")
		}
		if err := w.write(item); err != nil {
			return err
		}
	}
	w.out.WriteString(end)
	return nil
}

func (w *reprWriter) mapping(m Mapping) error {
	if !w.enter(reflect.ValueOf(m).Pointer()) {
		w.out.WriteString("{...}")
		return nil
	}
	defer w.leave()

	w.out.WriteByte('{')
	for i, key := range m.Keys() {
		if i != 0 {
			w.out.WriteString(", ")
		}
		if err := w.write(key); err != nil {
			return err
		}
		w.out.WriteString(": ")
		value, _, err := m.Get(key)
		if err != nil {
			return err
		}
		if err := w.write(value); err != nil {
			return err
		}
	}
	w.out.WriteByte('}')
	return nil
}

// containerEq reports whether two values are equal, as used for the items of a container.
func containerEq(a, b Object) (bool, error) {
	var c comparison
	return c.eq(a, b)
}

// maxCompare limits the values of one comparison. Lists can contain the same list
// many times on many levels, so a small script can ask for an endless comparison.
const maxCompare = 1 << 24

type comparison struct {
	depth int
	count int
}

func (c *comparison) eq(a, b Object) (bool, error) {
	c.count++
	if c.depth > DefaultMaxDepth || c.count > maxCompare {
		return false, tooDeep()
	}
	c.depth++
	defer func() { c.depth-- }()

	switch x := a.(type) {
	case Tuple:
		if y, ok := b.(Tuple); ok {
			return c.items(x, y)
		}
	case *List:
		if y, ok := b.(*List); ok {
			if x == y {
				return true, nil
			}
			return c.items(x.Items, y.Items)
		}
	case Mapping:
		if y, ok := b.(Mapping); ok {
			return c.mapping(x, y)
		}
	}
	res, err := Eq(a, b)
	if err != nil {
		return false, err
	}
	return ObjectIsTrue(res)
}

func (c *comparison) items(a, b []Object) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	for i := range a {
		if equal, err := c.eq(a[i], b[i]); err != nil || !equal {
			return false, err
		}
	}
	return true, nil
}

func (c *comparison) mapping(a, b Mapping) (bool, error) {
	if a.Len() != b.Len() {
		return false, nil
	}
	for _, key := range a.Keys() {
		av, _, err := a.Get(key)
		if err != nil {
			return false, err
		}
		bv, ok, err := b.Get(key)
		if err != nil || !ok {
			return false, err
		}
		if equal, err := c.eq(av, bv); err != nil || !equal {
			return false, err
		}
	}
	return true, nil
}

// itemsCompare returns -1, 0 or 1. It is used to order lists and tuples.
func itemsCompare(a, b []Object) (int, error) {
	var c comparison
	for i := 0; i < len(a) && i < len(b); i++ {
		equal, err := c.eq(a[i], b[i])
		if err != nil {
			return 0, err
		}
		if equal {
			continue
		}
		res, err := Lt(a[i], b[i])
		if err != nil {
			return 0, err
		}
		less, err := ObjectIsTrue(res)
		if err != nil {
			return 0, err
		}
		if less {
			return -1, nil
		}
		return 1, nil
	}
	switch {
	case len(a) < len(b):
		return -1, nil
	case len(a) > len(b):
		return 1, nil
	}
	return 0, nil
}

// Keys of the Go map in a Dict. Values that are equal in Python have the same key,
// such as 1, 1.0 and True.
type (
	bigKey   string
	bytesKey string
	tupleKey string
)

// maxKeySize limits the bytes of the key of a tuple.
const maxKeySize = 1 << 22

// hashKey returns the key of a value, or a TypeError when it can not be hashed.
// Instances of classes are only equal to themselves.
func hashKey(v Object, depth int) (interface{}, error) {
	if depth > DefaultMaxDepth {
		return nil, tooDeep()
	}
	switch x := v.(type) {
	case String, Int:
		return x, nil
	case Bool:
		if x {
			return Int(1), nil
		}
		return Int(0), nil
	case Float:
		if i := Int(x); Float(i) == x && x > -1<<62 && x < 1<<62 {
			return i, nil
		}
		return x, nil
	case *BigInt:
		if i := (*big.Int)(x); i.IsInt64() {
			return Int(i.Int64()), nil
		}
		return bigKey((*big.Int)(x).String()), nil
	case Bytes:
		return bytesKey(x), nil
	case Tuple:
		var out bytes.Buffer
		for _, item := range x {
			key, err := hashKey(item, depth+1)
			if err != nil {
				return nil, err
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
		return tupleKey(out.String()), nil
	case *List, *Set, Mapping:
		return nil, ExceptionNewf(TypeError, "unhashable type: '%s'", v.Type().Name)
	}
	if !reflect.TypeOf(v).Comparable() {
		return nil, ExceptionNewf(TypeError, "unhashable type: '%s'", v.Type().Name)
	}
	return v, nil
}

// isSame reports whether a and b are the same object.
func isSame(a, b Object) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b) && reflect.TypeOf(a).Comparable() && a == b
}

// Is reports whether a is b. A tuple and bytes are the same when they share their items.
func Is(a, b Object) bool {
	typ := reflect.TypeOf(a)
	if typ != reflect.TypeOf(b) {
		return false
	}
	if typ == nil || typ.Comparable() {
		return a == b
	}
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	switch typ.Kind() {
	case reflect.Slice:
		return x.Len() == y.Len() && (x.Len() == 0 || x.Pointer() == y.Pointer())
	case reflect.Map:
		return x.Pointer() == y.Pointer()
	}
	return false
}

// iterDepth returns how many iterators are in each other when a new one reads from
// iters, or an error when there are too many.
func iterDepth(iters ...Object) (int, error) {
	depth := 0
	for _, iter := range iters {
		inner := 0
		switch x := iter.(type) {
		case *Map:
			inner = x.depth
		case *Filter:
			inner = x.depth
		case *Zip:
			inner = x.depth
		case *EnumerateIterator:
			inner = x.depth
		}
		if inner > depth {
			depth = inner
		}
	}
	if depth >= DefaultMaxDepth {
		return 0, tooDeep()
	}
	return depth + 1, nil
}
