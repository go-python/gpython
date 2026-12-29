// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Dict and StringDict type
//
// Dict is the dict of scripts, it can have all kinds of keys and keeps their order.
// StringDict is used for variables, attributes and keyword arguments, which only have
// strings for keys. In Python both have the type dict.

package py

import (
	"sort"
)

const dictDoc = `dict() -> new empty dictionary
dict(mapping) -> new dictionary initialized from a mapping object's
    (key, value) pairs
dict(iterable) -> new dictionary initialized as if via:
    d = {}
    for k, v in iterable:
        d[k] = v
dict(**kwargs) -> new dictionary initialized with the name=value pairs
    in the keyword argument list.  For example:  dict(one=1, two=2)`

var (
	StringDictType = NewTypeX("dict", dictDoc, DictNew, nil)
	DictType       = StringDictType
	expectingDict  = ExceptionNewf(TypeError, "a dict is required")
)

// Mapping is a dict: a *Dict or a StringDict.
type Mapping interface {
	Object
	Len() int
	// Keys returns a new slice, in the order of the dict. A StringDict has no order, its keys are sorted.
	Keys() []Object
	Get(key Object) (value Object, ok bool, err error)
	Set(key, value Object) error
	Delete(key Object) (ok bool, err error)
}

var (
	_ Mapping = (*Dict)(nil)
	_ Mapping = StringDict(nil)
)

func keyError(key Object) error {
	return &Exception{Base: KeyError, Args: Tuple{key}, Dict: make(StringDict)}
}

func init() {
	method := func(name, doc string, min, max int, fn func(d Mapping, args Tuple) (Object, error)) {
		StringDictType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
			d, ok := self.(Mapping)
			if !ok {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'dict' object", name)
			}
			if err := checkArgs(name, args, min, max); err != nil {
				return nil, err
			}
			return fn(d, args)
		}, 0, doc)
	}

	method("items", "items() -> the (key, value) pairs", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		return &DictView{dict: d, kind: "dict_items"}, nil
	})
	method("keys", "keys() -> the keys", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		return &DictView{dict: d, kind: "dict_keys"}, nil
	})
	method("values", "values() -> the values", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		return &DictView{dict: d, kind: "dict_values"}, nil
	})
	method("get", "get(key, default=None) -> the value of key, or default when there is none", 1, 2, func(d Mapping, args Tuple) (Object, error) {
		value, ok, err := d.Get(args[0])
		if err != nil || ok {
			return value, err
		}
		if len(args) == 2 {
			return args[1], nil
		}
		return None, nil
	})
	method("pop", "pop(key[, default]) -> remove key and return its value", 1, 2, func(d Mapping, args Tuple) (Object, error) {
		value, ok, err := d.Get(args[0])
		if err != nil {
			return nil, err
		}
		if ok {
			_, err = d.Delete(args[0])
			return value, err
		}
		if len(args) == 2 {
			return args[1], nil
		}
		return nil, keyError(args[0])
	})
	method("popitem", "popitem() -> remove and return the last (key, value) pair", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		keys := d.Keys()
		if len(keys) == 0 {
			return nil, ExceptionNewf(KeyError, "popitem(): dictionary is empty")
		}
		key := keys[len(keys)-1]
		value, _, err := d.Get(key)
		if err != nil {
			return nil, err
		}
		_, err = d.Delete(key)
		return Tuple{key, value}, err
	})
	method("setdefault", "setdefault(key, default=None) -> the value of key, which is set to default when there is none", 1, 2, func(d Mapping, args Tuple) (Object, error) {
		value, ok, err := d.Get(args[0])
		if err != nil || ok {
			return value, err
		}
		value = None
		if len(args) == 2 {
			value = args[1]
		}
		return value, d.Set(args[0], value)
	})
	method("clear", "clear() -> remove all items", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		for _, key := range d.Keys() {
			if _, err := d.Delete(key); err != nil {
				return nil, err
			}
		}
		return None, nil
	})
	method("copy", "copy() -> a new dict with the same items", 0, 0, func(d Mapping, args Tuple) (Object, error) {
		out := NewDict()
		return out, updateMapping(out, d)
	})
	StringDictType.Dict["update"] = MustNewMethod("update", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		d, ok := self.(Mapping)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor 'update' requires a 'dict' object")
		}
		if err := checkArgs("update", args, 0, 1); err != nil {
			return nil, err
		}
		if len(args) == 1 {
			if err := updateMapping(d, args[0]); err != nil {
				return nil, err
			}
		}
		return None, updateMapping(d, kwargs)
	}, 0, "update([other], **kwargs) -> add the items of other, a dict or (key, value) pairs")
}

// checkArgs returns a TypeError when a method does not have min to max arguments.
func checkArgs(name string, args Tuple, min, max int) error {
	switch {
	case len(args) < min:
		return ExceptionNewf(TypeError, "%s expected at least %d arguments, got %d", name, min, len(args))
	case len(args) > max:
		return ExceptionNewf(TypeError, "%s expected at most %d arguments, got %d", name, max, len(args))
	}
	return nil
}

// updateMapping adds the items of a dict, or of a sequence of pairs.
func updateMapping(d Mapping, from Object) error {
	if m, ok := from.(Mapping); ok {
		for _, key := range m.Keys() {
			value, _, err := m.Get(key)
			if err != nil {
				return err
			}
			if err := d.Set(key, value); err != nil {
				return err
			}
		}
		return nil
	}

	var failure error
	i := 0
	err := Iterate(from, func(item Object) bool {
		pair, err := SequenceTuple(item)
		if err == nil && len(pair) != 2 {
			err = ExceptionNewf(ValueError, "dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
		}
		if err == nil {
			err = d.Set(pair[0], pair[1])
		}
		i++
		failure = err
		return err != nil
	})
	if failure != nil {
		return failure
	}
	return err
}

// Dict is a dict with all kinds of keys, which keeps their order.
type Dict struct {
	entries []dictEntry
	index   map[interface{}]int // position in entries by hashKey
}

type dictEntry struct {
	key, value Object // key is nil when it is deleted
}

// NewDict returns an empty dict.
func NewDict() *Dict { return &Dict{index: map[interface{}]int{}} }

// Type of this Dict object
func (d *Dict) Type() *Type { return StringDictType }

// Len returns the number of items.
func (d *Dict) Len() int { return len(d.index) }

// Keys returns the keys in the order they were added.
func (d *Dict) Keys() []Object {
	keys := make([]Object, 0, len(d.index))
	for _, entry := range d.entries {
		if entry.key != nil {
			keys = append(keys, entry.key)
		}
	}
	return keys
}

// Get returns the value of a key.
func (d *Dict) Get(key Object) (Object, bool, error) {
	hash, err := hashKey(key, 0)
	if err != nil {
		return nil, false, err
	}
	i, ok := d.index[hash]
	if !ok {
		return nil, false, nil
	}
	return d.entries[i].value, true, nil
}

// Set sets the value of a key.
func (d *Dict) Set(key, value Object) error {
	hash, err := hashKey(key, 0)
	if err != nil {
		return err
	}
	if i, ok := d.index[hash]; ok {
		d.entries[i].value = value
		return nil
	}
	d.index[hash] = len(d.entries)
	d.entries = append(d.entries, dictEntry{key, value})
	return nil
}

// Delete removes a key, and reports whether it was there.
func (d *Dict) Delete(key Object) (bool, error) {
	hash, err := hashKey(key, 0)
	if err != nil {
		return false, err
	}
	i, ok := d.index[hash]
	if !ok {
		return false, nil
	}
	delete(d.index, hash)
	d.entries[i] = dictEntry{}

	// Close the gaps when half of the entries is deleted.
	if len(d.entries) >= 16 && len(d.index) <= len(d.entries)/2 {
		moved := make(map[int]int, len(d.index))
		entries := make([]dictEntry, 0, len(d.index))
		for from, entry := range d.entries {
			if entry.key != nil {
				moved[from] = len(entries)
				entries = append(entries, entry)
			}
		}
		for hash, from := range d.index {
			d.index[hash] = moved[from]
		}
		d.entries = entries
	}
	return true, nil
}

// StringDict is a dictionary from string to object
//
// Used for variables etc where the keys can only be strings
type StringDict map[string]Object

// Len returns the number of items.
func (d StringDict) Len() int { return len(d) }

// Keys returns the sorted keys.
func (d StringDict) Keys() []Object {
	names := make([]string, 0, len(d))
	for name := range d {
		names = append(names, name)
	}
	sort.Strings(names)
	keys := make([]Object, len(names))
	for i, name := range names {
		keys[i] = String(name)
	}
	return keys
}

// Get returns the value of a key.
func (d StringDict) Get(key Object) (Object, bool, error) {
	name, ok := key.(String)
	if !ok {
		_, err := hashKey(key, 0)
		return nil, false, err
	}
	value, ok := d[string(name)]
	return value, ok, nil
}

// Set sets the value of a key, which has to be a string.
func (d StringDict) Set(key, value Object) error {
	name, ok := key.(String)
	if !ok {
		return ExceptionNewf(TypeError, "keys must be strings, not '%s'", key.Type().Name)
	}
	d[string(name)] = value
	return nil
}

// Delete removes a key, and reports whether it was there.
func (d StringDict) Delete(key Object) (bool, error) {
	_, ok, err := d.Get(key)
	if ok {
		delete(d, string(key.(String)))
	}
	return ok, err
}

// DictNew
func DictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "dict expected at most 1 argument, got %d", len(args))
	}
	out := NewDict()
	if len(args) == 1 {
		if err := updateMapping(out, args[0]); err != nil {
			return nil, err
		}
	}
	if err := updateMapping(out, kwargs); err != nil {
		return nil, err
	}
	return out, nil
}

// Type of this StringDict object
func (o StringDict) Type() *Type {
	return StringDictType
}

// Make a new dictionary
func NewStringDict() StringDict {
	return make(StringDict)
}

// Make a new dictionary with reservation for n entries
func NewStringDictSized(n int) StringDict {
	return make(StringDict, n)
}

// Checks that obj is exactly a dictionary and returns an error if not
//
// A *Dict is copied to a StringDict, which only works when all keys are strings.
func DictCheckExact(obj Object) (StringDict, error) {
	switch d := obj.(type) {
	case StringDict:
		return d, nil
	case *Dict:
		out := NewStringDictSized(d.Len())
		return out, updateMapping(out, d)
	}
	return nil, expectingDict
}

// Checks that obj is exactly a dictionary and returns an error if not
func DictCheck(obj Object) (StringDict, error) {
	// FIXME should be checking subclasses
	return DictCheckExact(obj)
}

// Copy a dictionary
func (d StringDict) Copy() StringDict {
	e := make(StringDict, len(d))
	for k, v := range d {
		e[k] = v
	}
	return e
}

// GetDict makes the variables of a StringDict available as attributes.
func (d StringDict) GetDict() StringDict {
	return d
}

var _ IGetDict = (*StringDict)(nil)

func mappingGetItem(d Mapping, key Object) (Object, error) {
	value, ok, err := d.Get(key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, keyError(key)
	}
	return value, nil
}

func mappingDelItem(d Mapping, key Object) (Object, error) {
	ok, err := d.Delete(key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, keyError(key)
	}
	return None, nil
}

func mappingContains(d Mapping, key Object) (Object, error) {
	_, ok, err := d.Get(key)
	if err != nil {
		return nil, err
	}
	return NewBool(ok), nil
}

func mappingIsEqual(a Mapping, other Object, want bool) (Object, error) {
	b, ok := other.(Mapping)
	if !ok {
		return NotImplemented, nil
	}
	equal, err := new(comparison).mapping(a, b)
	if err != nil {
		return nil, err
	}
	return NewBool(equal == want), nil
}

func (d *Dict) M__str__() (Object, error)  { return containerRepr(d) }
func (d *Dict) M__repr__() (Object, error) { return containerRepr(d) }
func (d *Dict) M__len__() (Object, error)  { return Int(d.Len()), nil }
func (d *Dict) M__bool__() (Object, error) { return NewBool(d.Len() > 0), nil }

// M__iter__ iterates over the keys
func (d *Dict) M__iter__() (Object, error) { return NewIterator(Tuple(d.Keys())), nil }

func (d *Dict) M__getitem__(key Object) (Object, error) { return mappingGetItem(d, key) }
func (d *Dict) M__delitem__(key Object) (Object, error) { return mappingDelItem(d, key) }
func (d *Dict) M__setitem__(key, value Object) (Object, error) {
	if err := d.Set(key, value); err != nil {
		return nil, err
	}
	return None, nil
}
func (d *Dict) M__contains__(key Object) (Object, error) { return mappingContains(d, key) }
func (d *Dict) M__eq__(other Object) (Object, error)     { return mappingIsEqual(d, other, true) }
func (d *Dict) M__ne__(other Object) (Object, error)     { return mappingIsEqual(d, other, false) }

func (d StringDict) M__str__() (Object, error)  { return containerRepr(d) }
func (d StringDict) M__repr__() (Object, error) { return containerRepr(d) }
func (d StringDict) M__len__() (Object, error)  { return Int(d.Len()), nil }
func (d StringDict) M__bool__() (Object, error) { return NewBool(d.Len() > 0), nil }

// M__iter__ iterates over the keys
func (d StringDict) M__iter__() (Object, error) { return NewIterator(Tuple(d.Keys())), nil }

func (d StringDict) M__getitem__(key Object) (Object, error) { return mappingGetItem(d, key) }
func (d StringDict) M__delitem__(key Object) (Object, error) { return mappingDelItem(d, key) }
func (d StringDict) M__setitem__(key, value Object) (Object, error) {
	if err := d.Set(key, value); err != nil {
		return nil, err
	}
	return None, nil
}
func (d StringDict) M__contains__(key Object) (Object, error) { return mappingContains(d, key) }
func (d StringDict) M__eq__(other Object) (Object, error)     { return mappingIsEqual(d, other, true) }
func (d StringDict) M__ne__(other Object) (Object, error)     { return mappingIsEqual(d, other, false) }

// DictView is the result of keys(), values() and items() of a dict.
type DictView struct {
	dict Mapping
	kind string // dict_keys, dict_values or dict_items
}

var DictViewType = NewType("dict_view", "the keys, values or items of a dict")

// Type of this DictView object
func (v *DictView) Type() *Type { return DictViewType }

func (v *DictView) items() (Tuple, error) {
	items := Tuple(v.dict.Keys())
	if v.kind == "dict_keys" {
		return items, nil
	}
	for i, key := range items {
		value, _, err := v.dict.Get(key)
		if err != nil {
			return nil, err
		}
		if v.kind == "dict_items" {
			value = Tuple{key, value}
		}
		items[i] = value
	}
	return items, nil
}

func (v *DictView) M__len__() (Object, error) { return Int(v.dict.Len()), nil }

func (v *DictView) M__iter__() (Object, error) {
	items, err := v.items()
	if err != nil {
		return nil, err
	}
	return NewIterator(items), nil
}

func (v *DictView) M__contains__(item Object) (Object, error) {
	if v.kind == "dict_keys" {
		return mappingContains(v.dict, item)
	}
	items, err := v.items()
	if err != nil {
		return nil, err
	}
	for _, other := range items {
		if equal, err := containerEq(item, other); err != nil || equal {
			return NewBool(equal), err
		}
	}
	return False, nil
}

func (v *DictView) M__repr__() (Object, error) {
	items, err := v.items()
	if err != nil {
		return nil, err
	}
	text, err := containerRepr(&List{Items: items})
	if err != nil {
		return nil, err
	}
	return String(v.kind) + "(" + text.(String) + ")", nil
}
