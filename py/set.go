// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Set and FrozenSet types

package py

var SetType = NewTypeX("set", "set() -> new empty set object\nset(iterable) -> new set object\n\nBuild an unordered collection of unique elements.", SetNew, nil)

// Set is a set. It keeps the order in which items are added.
type Set struct {
	dict *Dict // the items are the keys
}

// Type of this Set object
func (o *Set) Type() *Type {
	return SetType
}

// Make a new empty set
func NewSet() *Set {
	return &Set{dict: NewDict()}
}

// Make a new empty set with capacity for n items
func NewSetWithCapacity(n int) *Set {
	return NewSet()
}

// Make a new set with the items passed in
//
// Items that can not be hashed are left out, use Update to get an error.
func NewSetFromItems(items []Object) *Set {
	s := NewSet()
	for _, item := range items {
		_ = s.Add(item)
	}
	return s
}

func setItems(v Object) (*Set, error) {
	switch x := v.(type) {
	case *Set:
		return x, nil
	case *FrozenSet:
		return &x.Set, nil
	}
	return SequenceSet(v)
}

func init() {
	method := func(name, doc string, min, max int, fn func(s *Set, args Tuple) (Object, error)) {
		m := MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
			var s *Set
			switch x := self.(type) {
			case *Set:
				s = x
			case *FrozenSet:
				s = &x.Set
			default:
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'set' object", name)
			}
			if err := checkArgs(name, args, min, max); err != nil {
				return nil, err
			}
			return fn(s, args)
		}, 0, doc)
		SetType.Dict[name] = m
		switch name {
		case "add", "remove", "discard", "pop", "clear", "update":
		default:
			FrozenSetType.Dict[name] = m
		}
	}
	const many = 1 << 30

	method("add", "add(value)", 1, 1, func(s *Set, args Tuple) (Object, error) {
		return None, s.Add(args[0])
	})
	method("remove", "remove(value) -> remove value, a KeyError when it is not there", 1, 1, func(s *Set, args Tuple) (Object, error) {
		return mappingDelItem(s.dict, args[0])
	})
	method("discard", "discard(value) -> remove value when it is there", 1, 1, func(s *Set, args Tuple) (Object, error) {
		_, err := s.dict.Delete(args[0])
		return None, err
	})
	method("pop", "pop() -> remove and return a value", 0, 0, func(s *Set, args Tuple) (Object, error) {
		keys := s.dict.Keys()
		if len(keys) == 0 {
			return nil, ExceptionNewf(KeyError, "pop from an empty set")
		}
		_, err := s.dict.Delete(keys[0])
		return keys[0], err
	})
	method("clear", "clear() -> remove all values", 0, 0, func(s *Set, args Tuple) (Object, error) {
		s.dict = NewDict()
		return None, nil
	})
	method("copy", "copy() -> a new set with the same values", 0, 0, func(s *Set, args Tuple) (Object, error) {
		return s.combine(NewSet(), always, never), nil
	})
	method("update", "update(*others) -> add the values of others", 0, many, func(s *Set, args Tuple) (Object, error) {
		for _, arg := range args {
			other, err := setItems(arg)
			if err != nil {
				return nil, err
			}
			if err := s.Update(other.dict.Keys()); err != nil {
				return nil, err
			}
		}
		return None, nil
	})
	combine := func(name, doc string, fn func(a, b *Set) *Set) {
		method(name, doc, 0, many, func(s *Set, args Tuple) (Object, error) {
			out := s.combine(NewSet(), always, never)
			for _, arg := range args {
				other, err := setItems(arg)
				if err != nil {
					return nil, err
				}
				out = fn(out, other)
			}
			return out, nil
		})
	}
	combine("union", "union(*others) -> the values that are in any of the sets", (*Set).or)
	combine("intersection", "intersection(*others) -> the values that are in all sets", (*Set).and)
	combine("difference", "difference(*others) -> the values that are not in the others", (*Set).sub)
	combine("symmetric_difference", "symmetric_difference(other) -> the values that are in one of the sets", (*Set).xor)

	compare := func(name, doc string, fn func(a, b *Set) bool) {
		method(name, doc, 1, 1, func(s *Set, args Tuple) (Object, error) {
			other, err := setItems(args[0])
			if err != nil {
				return nil, err
			}
			return NewBool(fn(s, other)), nil
		})
	}
	compare("issubset", "issubset(other) -> whether all values are in other", (*Set).within)
	compare("issuperset", "issuperset(other) -> whether all values of other are in this set", func(a, b *Set) bool { return b.within(a) })
	compare("isdisjoint", "isdisjoint(other) -> whether no value is in both sets", func(a, b *Set) bool { return a.and(b).dict.Len() == 0 })
}

// Add an item to the set
func (s *Set) Add(item Object) error {
	return s.dict.Set(item, None)
}

func (s *Set) has(item Object) bool {
	_, ok, _ := s.dict.Get(item)
	return ok
}

func always(bool) bool  { return true }
func never(bool) bool   { return false }
func both(in bool) bool { return in }
func only(in bool) bool { return !in }

// combine makes a set of the items of s for which mine is true, and the items of
// other for which theirs is true. They are called with whether the item is in the other set.
func (s *Set) combine(other *Set, mine, theirs func(bool) bool) *Set {
	out := NewSet()
	for _, item := range s.dict.Keys() {
		if mine(other.has(item)) {
			_ = out.Add(item)
		}
	}
	for _, item := range other.dict.Keys() {
		if theirs(s.has(item)) {
			_ = out.Add(item)
		}
	}
	return out
}

func (s *Set) and(b *Set) *Set { return s.combine(b, both, never) }
func (s *Set) or(b *Set) *Set  { return s.combine(b, always, always) }
func (s *Set) sub(b *Set) *Set { return s.combine(b, only, never) }
func (s *Set) xor(b *Set) *Set { return s.combine(b, only, only) }

func (s *Set) within(other *Set) bool {
	for _, item := range s.dict.Keys() {
		if !other.has(item) {
			return false
		}
	}
	return true
}

// SetNew
func SetNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var iterable Object
	err := UnpackTuple(args, kwargs, "set", 0, 1, &iterable)
	if err != nil {
		return nil, err
	}
	if iterable != nil {
		return SequenceSet(iterable)
	}
	return NewSet(), nil
}

var FrozenSetType = NewTypeX("frozenset", "frozenset() -> empty frozenset object\nfrozenset(iterable) -> frozenset object\n\nBuild an immutable unordered collection of unique elements.", FrozenSetNew, nil)

type FrozenSet struct {
	Set
}

// FrozenSetNew
func FrozenSetNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	s, err := SetNew(metatype, args, kwargs)
	if err != nil {
		return nil, err
	}
	return &FrozenSet{Set: *s.(*Set)}, nil
}

// Type of this FrozenSet object
func (o *FrozenSet) Type() *Type {
	return FrozenSetType
}

// Make a new empty frozen set
func NewFrozenSet() *FrozenSet {
	return &FrozenSet{
		Set: *NewSet(),
	}
}

// Make a new set with the items passed in
func NewFrozenSetFromItems(items []Object) *FrozenSet {
	return &FrozenSet{
		Set: *NewSetFromItems(items),
	}
}

// Extend the set with items
func (s *Set) Update(items []Object) error {
	for _, item := range items {
		if err := s.Add(item); err != nil {
			return err
		}
	}
	return nil
}

func (s *Set) M__len__() (Object, error)  { return Int(s.dict.Len()), nil }
func (s *Set) M__bool__() (Object, error) { return NewBool(s.dict.Len() > 0), nil }
func (s *Set) M__repr__() (Object, error) { return containerRepr(s) }

func (s *FrozenSet) M__repr__() (Object, error) { return containerRepr(s) }

func (s *Set) M__iter__() (Object, error) { return NewIterator(Tuple(s.dict.Keys())), nil }

func (s *Set) M__contains__(item Object) (Object, error) { return mappingContains(s.dict, item) }

func (s *Set) operator(other Object, fn func(a, b *Set) Object) (Object, error) {
	switch b := other.(type) {
	case *Set:
		return fn(s, b), nil
	case *FrozenSet:
		return fn(s, &b.Set), nil
	}
	return NotImplemented, nil
}

func (s *Set) M__and__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return a.and(b) })
}

func (s *Set) M__or__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return a.or(b) })
}

func (s *Set) M__sub__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return a.sub(b) })
}

func (s *Set) M__xor__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return a.xor(b) })
}

func (s *Set) M__le__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return NewBool(a.within(b)) })
}

func (s *Set) M__ge__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return NewBool(b.within(a)) })
}

func (s *Set) M__lt__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return NewBool(a.within(b) && a.dict.Len() < b.dict.Len()) })
}

func (s *Set) M__gt__(other Object) (Object, error) {
	return s.operator(other, func(a, b *Set) Object { return NewBool(b.within(a) && b.dict.Len() < a.dict.Len()) })
}

func (s *Set) M__eq__(other Object) (Object, error) {
	switch other.(type) {
	case *Set, *FrozenSet:
		return s.operator(other, func(a, b *Set) Object { return NewBool(a.dict.Len() == b.dict.Len() && a.within(b)) })
	}
	return NotImplemented, nil
}

func (s *Set) M__ne__(other Object) (Object, error) {
	res, err := s.M__eq__(other)
	if err != nil || res == NotImplemented {
		return res, err
	}
	return NewBool(res == False), nil
}

// Check interface is satisfied
var (
	_ I__len__       = (*Set)(nil)
	_ I__bool__      = (*Set)(nil)
	_ I__iter__      = (*Set)(nil)
	_ I__contains__  = (*Set)(nil)
	_ richComparison = (*Set)(nil)
)
