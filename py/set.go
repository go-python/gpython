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
			res, err := fn(s, args)
			if set, ok := res.(*Set); ok && err == nil && self.Type() == FrozenSetType {
				return &FrozenSet{Set: *set}, nil
			}
			return res, err
		}, 0, doc)
		SetType.Dict[name] = m
		switch name {
		case "add", "remove", "discard", "pop", "clear", "update",
			"intersection_update", "difference_update", "symmetric_difference_update":
		case "copy":
			FrozenSetType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
				return self, checkArgs(name, args, 0, 0)
			}, 0, doc)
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
		return s.combine(NewSet(), always, never)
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
	// change is for a method that changes the set itself.
	change := func(name, doc string, max int, fn func(a, b *Set) (*Set, error)) {
		method(name, doc, 0, max, func(s *Set, args Tuple) (Object, error) {
			out := s
			for _, arg := range args {
				other, err := setItems(arg)
				if err != nil {
					return nil, err
				}
				if out, err = fn(out, other); err != nil {
					return nil, err
				}
			}
			s.dict = out.dict
			return None, nil
		})
	}
	change("intersection_update", "intersection_update(*others) -> keep the values that are in all sets", many, (*Set).and)
	change("difference_update", "difference_update(*others) -> remove the values of others", many, (*Set).sub)
	change("symmetric_difference_update", "symmetric_difference_update(other) -> keep the values that are in one of the sets", 1, (*Set).xor)

	combine := func(name, doc string, fn func(a, b *Set) (*Set, error)) {
		method(name, doc, 0, many, func(s *Set, args Tuple) (Object, error) {
			out, err := s.combine(NewSet(), always, never)
			for _, arg := range args {
				var other *Set
				if err == nil {
					other, err = setItems(arg)
				}
				if err != nil {
					return nil, err
				}
				out, err = fn(out, other)
			}
			return out, err
		})
	}
	combine("union", "union(*others) -> the values that are in any of the sets", (*Set).or)
	combine("intersection", "intersection(*others) -> the values that are in all sets", (*Set).and)
	combine("difference", "difference(*others) -> the values that are not in the others", (*Set).sub)
	combine("symmetric_difference", "symmetric_difference(other) -> the values that are in one of the sets", (*Set).xor)

	compare := func(name, doc string, fn func(a, b *Set) (bool, error)) {
		method(name, doc, 1, 1, func(s *Set, args Tuple) (Object, error) {
			other, err := setItems(args[0])
			if err != nil {
				return nil, err
			}
			ok, err := fn(s, other)
			return NewBool(ok), err
		})
	}
	compare("issubset", "issubset(other) -> whether all values are in other", (*Set).within)
	compare("issuperset", "issuperset(other) -> whether all values of other are in this set", func(a, b *Set) (bool, error) { return b.within(a) })
	compare("isdisjoint", "isdisjoint(other) -> whether no value is in both sets", func(a, b *Set) (bool, error) {
		common, err := a.and(b)
		return err == nil && common.dict.Len() == 0, err
	})
}

// Add an item to the set
func (s *Set) Add(item Object) error {
	return s.dict.Set(item, None)
}

func always(bool) bool  { return true }
func never(bool) bool   { return false }
func both(in bool) bool { return in }
func only(in bool) bool { return !in }

// combine makes a set of the items of s for which mine is true, and the items of
// other for which theirs is true. They are called with whether the item is in the other set.
func (s *Set) combine(other *Set, mine, theirs func(bool) bool) (*Set, error) {
	out := NewSet()
	add := func(from, other *Set, wanted func(bool) bool) error {
		for _, item := range from.dict.Keys() {
			_, ok, err := other.dict.Get(item)
			if err == nil && wanted(ok) {
				err = out.Add(item)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := add(s, other, mine); err != nil {
		return nil, err
	}
	return out, add(other, s, theirs)
}

func (s *Set) and(b *Set) (*Set, error) { return s.combine(b, both, never) }
func (s *Set) or(b *Set) (*Set, error)  { return s.combine(b, always, always) }
func (s *Set) sub(b *Set) (*Set, error) { return s.combine(b, only, never) }
func (s *Set) xor(b *Set) (*Set, error) { return s.combine(b, only, only) }

func (s *Set) within(other *Set) (bool, error) {
	for _, item := range s.dict.Keys() {
		if _, ok, err := other.dict.Get(item); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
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
	hash *int64 // nil until it is needed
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

// otherSet returns the set of a value that can be used with an operator of a set.
func otherSet(v Object) (*Set, bool, error) {
	switch b := v.(type) {
	case *Set:
		return b, true, nil
	case *FrozenSet:
		return &b.Set, true, nil
	case *DictView:
		if b.kind == "dict_values" {
			return nil, false, nil
		}
		s, err := SequenceSet(b)
		return s, true, err
	}
	return nil, false, nil
}

func (s *Set) operator(other Object, fn func(a, b *Set) (*Set, error)) (Object, error) {
	b, ok, err := otherSet(other)
	if err != nil {
		return nil, err
	}
	if !ok {
		return NotImplemented, nil
	}
	return fn(s, b)
}

// operator gives a frozenset when the left side is one.
func (s *FrozenSet) operator(other Object, fn func(a, b *Set) (*Set, error)) (Object, error) {
	res, err := s.Set.operator(other, fn)
	if set, ok := res.(*Set); ok && err == nil {
		return &FrozenSet{Set: *set}, nil
	}
	return res, err
}

func (s *Set) compare(other Object, fn func(a, b *Set) (bool, error)) (Object, error) {
	b, ok, err := otherSet(other)
	if err != nil {
		return nil, err
	}
	if !ok {
		return NotImplemented, nil
	}
	res, err := fn(s, b)
	return NewBool(res), err
}

func (s *Set) M__and__(other Object) (Object, error) { return s.operator(other, (*Set).and) }
func (s *Set) M__or__(other Object) (Object, error)  { return s.operator(other, (*Set).or) }
func (s *Set) M__sub__(other Object) (Object, error) { return s.operator(other, (*Set).sub) }
func (s *Set) M__xor__(other Object) (Object, error) { return s.operator(other, (*Set).xor) }

// change is for the operators that change the set itself, such as &=.
func (s *Set) change(other Object, fn func(b *Set) error) (Object, error) {
	b, ok, err := otherSet(other)
	if err != nil {
		return nil, err
	}
	if !ok {
		return NotImplemented, nil
	}
	return s, fn(b)
}

func (s *Set) M__iand__(other Object) (Object, error) {
	return s.change(other, func(b *Set) error {
		res, err := s.and(b)
		if err == nil {
			s.dict = res.dict
		}
		return err
	})
}

func (s *Set) M__ior__(other Object) (Object, error) {
	return s.change(other, func(b *Set) error { return s.Update(b.dict.Keys()) })
}

func (s *Set) M__isub__(other Object) (Object, error) {
	return s.change(other, func(b *Set) error {
		for _, item := range b.dict.Keys() {
			if _, err := s.dict.Delete(item); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Set) M__ixor__(other Object) (Object, error) {
	return s.change(other, func(b *Set) error {
		res, err := s.xor(b)
		if err == nil {
			s.dict = res.dict
		}
		return err
	})
}

// A frozenset can not change, so these give a new one.
func (s *FrozenSet) M__iand__(other Object) (Object, error) { return s.operator(other, (*Set).and) }
func (s *FrozenSet) M__ior__(other Object) (Object, error)  { return s.operator(other, (*Set).or) }
func (s *FrozenSet) M__isub__(other Object) (Object, error) { return s.operator(other, (*Set).sub) }
func (s *FrozenSet) M__ixor__(other Object) (Object, error) { return s.operator(other, (*Set).xor) }

func (s *FrozenSet) M__and__(other Object) (Object, error) { return s.operator(other, (*Set).and) }
func (s *FrozenSet) M__or__(other Object) (Object, error)  { return s.operator(other, (*Set).or) }
func (s *FrozenSet) M__sub__(other Object) (Object, error) { return s.operator(other, (*Set).sub) }
func (s *FrozenSet) M__xor__(other Object) (Object, error) { return s.operator(other, (*Set).xor) }

func (s *Set) M__le__(other Object) (Object, error) { return s.compare(other, (*Set).within) }

func (s *Set) M__ge__(other Object) (Object, error) {
	return s.compare(other, func(a, b *Set) (bool, error) { return b.within(a) })
}

func (s *Set) M__lt__(other Object) (Object, error) {
	return s.compare(other, func(a, b *Set) (bool, error) {
		if a.dict.Len() >= b.dict.Len() {
			return false, nil
		}
		return a.within(b)
	})
}

func (s *Set) M__gt__(other Object) (Object, error) {
	return s.compare(other, func(a, b *Set) (bool, error) {
		if b.dict.Len() >= a.dict.Len() {
			return false, nil
		}
		return b.within(a)
	})
}

func (s *Set) M__eq__(other Object) (Object, error) {
	return s.compare(other, func(a, b *Set) (bool, error) {
		if a.dict.Len() != b.dict.Len() {
			return false, nil
		}
		return a.within(b)
	})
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
