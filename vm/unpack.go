// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The opcodes for *a and **a in lists, tuples, sets, dicts and calls

package vm

import (
	"github.com/donseba/gpython/py"
)

// unpack pops count iterables and calls add with all of their items.
func (vm *Vm) unpack(count int32, add func(item py.Object) error) error {
	parts := vm.frame.Stack[len(vm.frame.Stack)-int(count):]
	items := 0
	for _, part := range parts {
		var failure error
		err := py.Iterate(part, func(item py.Object) bool {
			if failure = vm.limits.NextItem(&items); failure == nil {
				failure = add(item)
			}
			return failure != nil
		})
		if failure != nil {
			return failure
		}
		if err != nil {
			return err
		}
	}
	vm.DROPN(int(count))
	return vm.limits.Build(items)
}

func do_BUILD_LIST_UNPACK(vm *Vm, count int32) error {
	list := py.NewList()
	err := vm.unpack(count, func(item py.Object) error {
		list.Append(item)
		return nil
	})
	if err == nil {
		vm.PUSH(list)
	}
	return err
}

func do_BUILD_TUPLE_UNPACK(vm *Vm, count int32) error {
	tuple := py.Tuple{}
	err := vm.unpack(count, func(item py.Object) error {
		tuple = append(tuple, item)
		return nil
	})
	if err == nil {
		vm.PUSH(tuple)
	}
	return err
}

func do_BUILD_SET_UNPACK(vm *Vm, count int32) error {
	set := py.NewSet()
	err := vm.unpack(count, func(item py.Object) error {
		if err := vm.limits.Entry(); err != nil {
			return err
		}
		return set.Add(item)
	})
	if err == nil {
		vm.PUSH(set)
	}
	return err
}

func do_BUILD_MAP_UNPACK(vm *Vm, count int32) error {
	return vm.unpackMaps(count, false)
}

func do_BUILD_MAP_UNPACK_WITH_CALL(vm *Vm, count int32) error {
	return vm.unpackMaps(count, true)
}

func (vm *Vm) unpackMaps(count int32, call bool) error {
	out := py.NewDict()
	for _, part := range vm.frame.Stack[len(vm.frame.Stack)-int(count):] {
		mapping, err := py.MakeMapping(part)
		if err != nil {
			return err
		}
		for _, key := range mapping.Keys() {
			if err := vm.limits.Entry(); err != nil {
				return err
			}
			if call {
				name, ok := key.(py.String)
				if !ok {
					return py.ExceptionNewf(py.TypeError, "keywords must be strings")
				}
				_, found, err := out.Get(key)
				if err != nil {
					return err
				}
				if found {
					return py.ExceptionNewf(py.TypeError, "got multiple values for keyword argument '%s'", string(name))
				}
			}
			value, _, err := mapping.Get(key)
			if err != nil {
				return err
			}
			if err := out.Set(key, value); err != nil {
				return err
			}
		}
	}
	vm.DROPN(int(count))
	vm.PUSH(out)
	return nil
}
