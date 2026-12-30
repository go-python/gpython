// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The names of the attributes of a value

package py

import (
	"reflect"
	"sort"
	"strings"
)

// Dir returns the sorted names of the attributes of a value, as dir() does.
// limits can be nil.
func Dir(v Object, limits *Limits) (*List, error) {
	if class := classOf(v); class != nil && class.Lookup("__dir__") != nil {
		res, _, err := TypeCall0(v, "__dir__")
		if err != nil {
			return nil, err
		}
		names, count := NewList(), 0
		var failure error
		err = Iterate(res, func(name Object) bool {
			names.Append(name)
			failure = limits.nextItem(&count)
			return failure != nil
		})
		if failure != nil {
			return nil, failure
		}
		if err != nil {
			return nil, err
		}
		return names, SortInPlace(names, StringDict{}, "dir")
	}

	names := map[string]bool{}
	add := func(attributes StringDict) {
		for name := range attributes {
			names[name] = true
		}
	}
	addClass := func(class *Type) {
		add(class.Dict)
		for _, base := range class.Mro {
			add(base.(*Type).Dict)
		}
		for _, name := range []string{"__class__", "__doc__", "__eq__", "__init__", "__ne__", "__repr__", "__str__"} {
			names[name] = true
		}
	}

	switch x := v.(type) {
	case *Module:
		add(x.Globals)
		return sortedNames(names), nil
	case StringDict:
		// The keys of a dict are not attributes
		addClass(x.Type())
	case *Type:
		if !x.IsInstance() {
			addClass(x)
			names["__name__"], names["__dict__"] = true, true
			return sortedNames(names), nil
		}
		add(x.Dict)
		addClass(x.Type())
		names["__dict__"] = true
		return sortedNames(names), nil
	case IGetDict:
		add(x.GetDict())
		addClass(v.Type())
	default:
		addClass(v.Type())
	}
	// The special methods that are written in Go
	typ := reflect.TypeOf(v)
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if strings.HasPrefix(name, "M__") && strings.HasSuffix(name, "__") {
			names[name[1:]] = true
		}
	}
	return sortedNames(names), nil
}

func sortedNames(names map[string]bool) *List {
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)
	list := NewListSized(len(sorted))
	for i, name := range sorted {
		list.Items[i] = String(name)
	}
	return list
}

// DirNames returns the sorted names of variables, for a dir() without a value.
func DirNames(variables StringDict) *List {
	list := NewList()
	for _, name := range variables.Keys() {
		list.Append(name)
	}
	return list
}
