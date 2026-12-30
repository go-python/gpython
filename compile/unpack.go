// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Compile *a and **a in lists, tuples, sets, dicts and calls

package compile

import (
	"github.com/donseba/gpython/ast"
	"github.com/donseba/gpython/py"
	"github.com/donseba/gpython/vm"
)

func hasStarred(elts []ast.Expr) bool {
	for _, elt := range elts {
		if _, ok := elt.(*ast.Starred); ok {
			return true
		}
	}
	return false
}

// unpack leaves a list, tuple or set on the stack with the items of elts, some of which
// are Starred. It makes tuples of the others, and joins them all with op.
func (c *compiler) unpack(op vm.OpCode, elts []ast.Expr) {
	parts, plain := uint32(0), uint32(0)
	flush := func() {
		if plain > 0 {
			c.OpArg(vm.BUILD_TUPLE, plain)
			parts++
			plain = 0
		}
	}
	for _, elt := range elts {
		if starred, ok := elt.(*ast.Starred); ok {
			flush()
			c.Expr(starred.Value)
			parts++
			continue
		}
		c.Expr(elt)
		plain++
	}
	flush()
	c.OpArg(op, parts)
}

// unpackMaps leaves a dict on the stack. A value without a key is a dict to add.
func (c *compiler) unpackMaps(op vm.OpCode, keys, values []ast.Expr) {
	parts := uint32(0)
	open := false
	for i, key := range keys {
		if key == nil {
			c.Expr(values[i])
			parts++
			open = false
			continue
		}
		if !open {
			c.OpArg(vm.BUILD_MAP, 0)
			parts++
			open = true
		}
		c.Expr(values[i])
		c.Expr(key)
		c.Op(vm.STORE_MAP)
	}
	c.OpArg(op, parts)
}

// needsUnpack reports whether the arguments of a call do not fit in one of the
// CALL_FUNCTION opcodes, which have room for 255 arguments of each kind.
func needsUnpack(count int, args []ast.Expr, keywords []*ast.Keyword) bool {
	if count > 255 || len(keywords) > 255 || hasStarred(args) {
		return true
	}
	for _, keyword := range keywords {
		if keyword.Arg == "" {
			return true
		}
	}
	return false
}

// callUnpack calls a function with one tuple and one dict of arguments.
func (c *compiler) callUnpack(n int, args []ast.Expr, keywords []*ast.Keyword, starargs, kwargs ast.Expr) {
	if starargs != nil {
		args = append(append([]ast.Expr(nil), args...), &ast.Starred{Value: starargs, Ctx: ast.Load})
	}
	c.unpack(vm.BUILD_TUPLE_UNPACK, args)
	op := vm.CALL_FUNCTION_VAR

	if len(keywords) > 0 || kwargs != nil {
		var keys, values []ast.Expr
		seen := map[ast.Identifier]bool{}
		for _, keyword := range keywords {
			if keyword.Arg == "" {
				keys = append(keys, nil)
			} else {
				if seen[keyword.Arg] {
					c.panicSyntaxErrorf(keyword, "keyword argument repeated")
				}
				seen[keyword.Arg] = true
				keys = append(keys, &ast.Str{ExprBase: ast.ExprBase{Pos: keyword.Pos}, S: py.String(keyword.Arg)})
			}
			values = append(values, keyword.Value)
		}
		if kwargs != nil {
			keys, values = append(keys, nil), append(values, kwargs)
		}
		c.unpackMaps(vm.BUILD_MAP_UNPACK_WITH_CALL, keys, values)
		op = vm.CALL_FUNCTION_VAR_KW
	}
	c.OpArg(op, uint32(n))
}
