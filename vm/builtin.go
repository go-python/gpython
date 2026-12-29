// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Implement builtin functions eval and exec

package vm

import (
	"strings"

	"github.com/go-python/gpython/py"
)

func builtinEvalOrExec(ctx py.Context, args py.Tuple, kwargs, currentLocals, currentGlobals, builtins py.StringDict, mode py.CompileMode) (py.Object, error) {
	var (
		cmd     py.Object
		globals py.Object = py.None
		locals  py.Object = py.None
	)
	err := py.UnpackTuple(args, kwargs, string(mode), 1, 3, &cmd, &globals, &locals)
	if err != nil {
		return nil, err
	}
	if globals == py.None {
		globals = currentGlobals
		if locals == py.None {
			locals = currentLocals
		}
	} else if locals == py.None {
		locals = globals
	}
	// FIXME this can be a mapping too
	globalsDict, err := py.DictCheck(globals)
	if err != nil {
		return nil, py.ExceptionNewf(py.TypeError, "globals must be a dict")
	}
	localsDict, err := py.DictCheck(locals)
	if err != nil {
		return nil, py.ExceptionNewf(py.TypeError, "locals must be a dict")
	}

	// Set __builtins__ if not set
	if _, ok := globalsDict["__builtins__"]; !ok {
		globalsDict["__builtins__"] = builtins
	}

	var codeStr string
	var code *py.Code
	switch x := cmd.(type) {
	case *py.Code:
		code = x
	case py.String:
		codeStr = string(x)
	case py.Bytes:
		codeStr = string(x)
	default:
		return nil, py.ExceptionNewf(py.TypeError, "%s() arg 1 must be a string, bytes or code object", mode)

	}
	if code == nil {
		codeStr = strings.TrimLeft(codeStr, " \t")
		code, err = py.Compile(codeStr, "<string>", mode, 0, true)
		if err != nil {
			return nil, err
		}
	}
	if code.GetNumFree() > 0 {
		return nil, py.ExceptionNewf(py.TypeError, "code passed to %s() may not contain free variables", mode)
	}
	res, err := ctx.RunCode(code, globalsDict, localsDict, nil)

	// The code ran with a copy of a *py.Dict, because variables are in a StringDict.
	for _, d := range []struct {
		to   py.Object
		from py.StringDict
	}{{globals, globalsDict}, {locals, localsDict}} {
		if to, ok := d.to.(*py.Dict); ok {
			for name, value := range d.from {
				if err := to.Set(py.String(name), value); err != nil {
					return nil, err
				}
			}
		}
	}
	return res, err
}

func builtinEval(ctx py.Context, args py.Tuple, kwargs, currentLocals, currentGlobals, builtins py.StringDict) (py.Object, error) {
	return builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, py.EvalMode)
}

func builtinExec(ctx py.Context, args py.Tuple, kwargs, currentLocals, currentGlobals, builtins py.StringDict) (py.Object, error) {
	_, err := builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, py.ExecMode)
	if err != nil {
		return nil, err
	}
	return py.None, nil
}

// builtinSuper implements super(). Without arguments it uses the class of the
// method that calls it, and the first argument of that method.
func builtinSuper(args py.Tuple, kwargs py.StringDict, f *py.Frame) (py.Object, error) {
	if len(kwargs) > 0 {
		return nil, py.ExceptionNewf(py.TypeError, "super() takes no keyword arguments")
	}
	switch len(args) {
	case 2:
		return py.NewSuper(args[0], args[1])
	case 0:
	default:
		return nil, py.ExceptionNewf(py.TypeError, "super() needs a class and a value, or no arguments")
	}

	var class, self py.Object
	cells := len(f.Code.Cellvars)
	for i, name := range f.Code.Freevars {
		if name == "__class__" {
			class = f.CellAndFreeVars[cells+i].(*py.Cell).Get()
		}
	}
	if f.Code.Argcount > 0 {
		self = f.LocalVars[0]
		for i, name := range f.Code.Cellvars {
			if self == nil && name == f.Code.Varnames[0] {
				self = f.CellAndFreeVars[i].(*py.Cell).Get()
			}
		}
	}
	if class == nil {
		return nil, py.ExceptionNewf(py.RuntimeError, "super(): __class__ cell not found")
	}
	if self == nil {
		return nil, py.ExceptionNewf(py.RuntimeError, "super(): no arguments")
	}
	return py.NewSuper(class, self)
}
