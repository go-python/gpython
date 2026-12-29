// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Super object

package py

var SuperType = NewType("super", "super() -> the methods of the base classes, for use in a method")

// Super finds the attributes of a value in the classes after a class.
type Super struct {
	class *Type  // look after this class
	self  Object // the instance, or a class in a classmethod
	owner *Type  // the class of self
}

// NewSuper returns super(class, self)
func NewSuper(class, self Object) (*Super, error) {
	t, ok := class.(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "super() argument 1 must be type, not %s", class.Type().Name)
	}
	owner := self.Type()
	if !owner.IsSubtype(t) {
		if owner, ok = self.(*Type); !ok || !owner.IsSubtype(t) {
			return nil, ExceptionNewf(TypeError, "super(type, obj): obj must be an instance or subtype of type")
		}
	}
	return &Super{class: t, self: self, owner: owner}, nil
}

// Type of this object
func (s *Super) Type() *Type { return SuperType }

var superInit = MustNewMethod("__init__", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if e, ok := self.(*Exception); ok {
		e.Args = args.Copy()
	}
	return None, nil
}, 0, "__init__()")

func (s *Super) M__getattribute__(name string) (Object, error) {
	mro := s.owner.Mro
	for i, class := range mro {
		if class != Object(s.class) {
			continue
		}
		for _, base := range mro[i+1:] {
			value, ok := base.(*Type).Dict[name]
			if !ok {
				continue
			}
			if getter, ok := value.(I__get__); ok {
				if s.self == Object(s.owner) {
					return getter.M__get__(None, s.owner)
				}
				return getter.M__get__(s.self, s.owner)
			}
			return value, nil
		}
	}
	if name == "__init__" {
		return NewBoundMethod(s.self, superInit), nil
	}
	return nil, ExceptionNewf(AttributeError, "'super' object has no attribute '%s'", name)
}
