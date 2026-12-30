// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Helpers of the grammar for *a and **a, := and annotations of variables

package parser

import (
	"github.com/donseba/gpython/ast"
)

// addArgument adds an argument to those of a call. A *a is a Starred in Args and a
// **a is a Keyword without a name.
func addArgument(yylex yyLexer, call, argument *ast.Call) *ast.Call {
	unpacked := false
	for _, keyword := range call.Keywords {
		unpacked = unpacked || keyword.Arg == ""
	}
	for _, arg := range argument.Args {
		_, starred := arg.(*ast.Starred)
		switch {
		case starred && unpacked:
			yylex.(*yyLex).SyntaxError("iterable argument unpacking follows keyword argument unpacking")
		case !starred && unpacked:
			yylex.(*yyLex).SyntaxError("positional argument follows keyword argument unpacking")
		case !starred && len(call.Keywords) > 0:
			yylex.(*yyLex).SyntaxError("positional argument follows keyword argument")
		}
	}
	call.Args = append(call.Args, argument.Args...)
	call.Keywords = append(call.Keywords, argument.Keywords...)
	return call
}

// starArguments moves one *a after the other positional arguments to Starargs, and one
// **a after the keywords to Kwargs. In other calls they stay in Args and Keywords.
func starArguments(call *ast.Call) *ast.Call {
	stars := 0
	for _, arg := range call.Args {
		if _, ok := arg.(*ast.Starred); ok {
			stars++
		}
	}
	unpacked := 0
	for _, keyword := range call.Keywords {
		if keyword.Arg == "" {
			unpacked++
		}
	}
	if last := len(call.Args) - 1; stars == 1 {
		if starred, ok := call.Args[last].(*ast.Starred); ok {
			call.Starargs = starred.Value
			call.Args = call.Args[:last]
		}
	}
	if last := len(call.Keywords) - 1; unpacked == 1 && call.Keywords[last].Arg == "" {
		call.Kwargs = call.Keywords[last].Value
		call.Keywords = call.Keywords[:last]
	}
	if len(call.Args) == 0 {
		call.Args = nil
	}
	if len(call.Keywords) == 0 {
		call.Keywords = nil
	}
	return call
}

// checkElement refuses [*a for a in b]
func checkElement(yylex yyLexer, element ast.Expr) {
	if _, ok := element.(*ast.Starred); ok {
		yylex.(*yyLex).SyntaxError("iterable unpacking cannot be used in comprehension")
	}
}

// namedExpr makes the node of target := value
func namedExpr(yylex yyLexer, pos ast.Pos, target, value ast.Expr) ast.Expr {
	name, ok := target.(*ast.Name)
	if !ok {
		yylex.(*yyLex).SyntaxError("cannot use assignment expressions with this target")
		return value
	}
	name.Ctx = ast.Store
	return &ast.NamedExpr{ExprBase: ast.ExprBase{Pos: pos}, Target: name, Value: value}
}

// annotated makes the node of target: annotation = value. The value can be nil.
func annotated(yylex yyLexer, pos ast.Pos, target, annotation, value ast.Expr) ast.Stmt {
	switch target.(type) {
	case *ast.Name, *ast.Attribute, *ast.Subscript:
		setCtx(yylex, target, ast.Store)
	case *ast.Tuple, *ast.List:
		yylex.(*yyLex).SyntaxError("only single target (not tuple) can be annotated")
	default:
		yylex.(*yyLex).SyntaxError("illegal target for annotation")
	}
	return &ast.AnnAssign{StmtBase: ast.StmtBase{Pos: pos}, Target: target, Annotation: annotation, Value: value}
}
