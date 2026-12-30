// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Generator objects

package py

// A python Generator object
type Generator struct {
	// Note: gi_frame can be NULL if the generator is "finished"
	Frame *Frame

	// True if generator is being executed.
	Running bool

	// The code object backing the generator
	Code *Code

	// List of weak reference.
	Weakreflist Object

	// True if the function has returned or raised an exception
	done bool
}

var GeneratorType = NewType("generator", "generator object")

func init() {
	// FIXME would like to do this with introspection
	GeneratorType.Dict["send"] = MustNewMethod("send", func(self Object, value Object) (Object, error) {
		return self.(*Generator).Send(value)
	}, 0, "send(arg) -> send 'arg' into generator,\nreturn next yielded value or raise StopIteration.")
	GeneratorType.Dict["throw"] = MustNewMethod("throw", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(*Generator).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in generator,\nreturn next yielded value or raise StopIteration.")
	GeneratorType.Dict["close"] = MustNewMethod("close", func(self Object) (Object, error) {
		return self.(*Generator).Close()
	}, 0, "close() -> raise GeneratorExit inside generator.")
}

// Type of this object
func (o *Generator) Type() *Type {
	return GeneratorType
}

// Define a new generator
func NewGenerator(frame *Frame) *Generator {
	g := &Generator{
		Frame:   frame,
		Running: false,
		Code:    frame.Code,
	}
	return g
}

func (it *Generator) M__iter__() (Object, error) {
	return it, nil
}

// generator.__next__()
//
// Starts the execution of a generator function or resumes it at the
// last executed yield expression. When a generator function is
// resumed with a __next__() method, the current yield expression
// always evaluates to None. The execution then continues to the next
// yield expression, where the generator is suspended again, and the
// value of the expression_list is returned to next()‘s caller. If the
// generator exits without yielding another value, a StopIteration
// exception is raised.
//
// This method is normally called implicitly, e.g. by a for loop, or by the built-in next() function.
func (it *Generator) M__next__() (Object, error) {
	return it.Send(None)
}

// generator.send(value)
//
// Resumes the execution and “sends” a value into the generator
// function. The value argument becomes the result of the current
// yield expression. The send() method returns the next value yielded
// by the generator, or raises StopIteration if the generator exits
// without yielding another value. When send() is called to start the
// generator, it must be called with None as the argument, because
// there is no yield expression that could receive the value.
func (it *Generator) Send(arg Object) (Object, error) {
	if it.Running {
		return nil, ExceptionNewf(ValueError, "generator already executing")
	}
	if it.done {
		return nil, StopIteration
	}
	if it.Frame.Lasti == 0 {
		if arg != None {
			return nil, ExceptionNewf(TypeError, "can't send non-None value to a just-started generator")
		}
	} else {
		// Push arg onto the frame's value stack
		it.Frame.Stack = append(it.Frame.Stack, arg)
	}
	return it.run()
}

// run continues the function until it yields, returns or raises an exception.
func (it *Generator) run() (Object, error) {
	it.Running = true
	res, err := VmRunFrame(it.Frame)
	it.Running = false
	if err != nil {
		it.done = true
		return nil, err
	}
	if it.Frame.Yielded {
		return res, nil
	}
	it.done = true
	if res == nil || res == None {
		return nil, StopIteration
	}
	return nil, exceptionNew(StopIteration, Tuple{res})
}

// StopValue returns the value of a StopIteration, which is what the function of a
// generator returned. It returns false for other errors.
func StopValue(err error) (Object, bool) {
	if !IsException(StopIteration, err) {
		return nil, false
	}
	var e *Exception
	switch x := err.(type) {
	case *Exception:
		e = x
	case ExceptionInfo:
		e, _ = x.Value.(*Exception)
	case *ExceptionInfo:
		e, _ = x.Value.(*Exception)
	}
	if e != nil {
		if args, ok := e.Args.(Tuple); ok && len(args) > 0 {
			return args[0], true
		}
	}
	return None, true
}

// generator.throw(type[, value[, traceback]])
//
// Raises an exception of type type at the point where generator was
// paused, and returns the next value yielded by the generator
// function. If the generator exits without yielding another value, a
// StopIteration exception is raised. If the generator function does
// not catch the passed-in exception, or raises a different exception,
// then that exception propagates to the caller.
func (it *Generator) Throw(args Tuple, kwargs StringDict) (Object, error) {
	if len(kwargs) != 0 {
		return nil, ExceptionNewf(TypeError, "throw() takes no keyword arguments")
	}
	if err := checkArgs("throw", args, 1, 3); err != nil {
		return nil, err
	}
	exception, err := thrownException(args)
	if err != nil {
		return nil, err
	}
	return it.throw(exception)
}

func thrownException(args Tuple) (*Exception, error) {
	var value Object = None
	if len(args) > 1 {
		value = args[1]
	}
	if e, ok := args[0].(*Exception); ok {
		if value != None {
			return nil, ExceptionNewf(TypeError, "instance exception may not have a separate value")
		}
		return e, nil
	}
	class, ok := args[0].(*Type)
	if !ok || !ExceptionClassCheck(class) {
		return nil, ExceptionNewf(TypeError, "exceptions must be classes or instances deriving from BaseException, not %s", args[0].Type().Name)
	}
	var values Tuple
	switch x := value.(type) {
	case NoneType:
	case *Exception:
		return x, nil
	case Tuple:
		values = x
	default:
		values = Tuple{x}
	}
	res, err := Call(class, values, nil)
	if err != nil {
		return nil, err
	}
	e, ok := res.(*Exception)
	if !ok {
		return nil, ExceptionNewf(TypeError, "calling %s should have returned an instance of BaseException", class.Name)
	}
	return e, nil
}

func (it *Generator) throw(exception *Exception) (Object, error) {
	if it.Running {
		return nil, ExceptionNewf(ValueError, "generator already executing")
	}
	if it.done {
		return nil, exception
	}
	if inner := VmYieldFrom(it.Frame); inner != nil {
		// The function waits for another generator with yield from, so that one gets the exception
		it.Running = true
		res, handled, err := throwInto(inner, exception)
		it.Running = false
		switch {
		case !handled && err == nil:
		case err == nil:
			return res, nil
		default:
			if value, ok := StopValue(err); ok {
				// Continue after the yield from, with the value that was returned
				it.Frame.Stack[len(it.Frame.Stack)-1] = value
				it.Frame.Lasti++
				return it.run()
			}
			raised, ok := errorException(err)
			if !ok {
				it.done = true
				return nil, err
			}
			exception = raised
		}
	}
	it.Frame.Thrown = exception
	return it.run()
}

// errorException returns the exception of an error of the vm. It returns false when
// the script has to stop.
func errorException(err error) (*Exception, bool) {
	switch x := err.(type) {
	case *Exception:
		return x, true
	case *Type:
		return MakeException(x), true
	case ExceptionInfo:
		e, ok := x.Value.(*Exception)
		return e, ok
	}
	return nil, false
}

// throwInto raises an exception in the iterator of a yield from. It returns false
// when the iterator can not handle exceptions.
func throwInto(inner Object, exception *Exception) (res Object, handled bool, err error) {
	if exception.Base.IsSubtype(GeneratorExit) {
		if g, ok := inner.(*Generator); ok {
			_, err = g.Close()
			return nil, false, err
		}
		_, _, err = TypeCall0(inner, "close")
		return nil, false, err
	}
	if g, ok := inner.(*Generator); ok {
		res, err = g.throw(exception)
		return res, true, err
	}
	return TypeCall1(inner, "throw", exception)
}

// generator.close()
//
// Raises a GeneratorExit at the point where the generator function
// was paused. If the generator function then raises StopIteration (by
// exiting normally, or due to already being closed) or GeneratorExit
// (by not catching the exception), close returns to its caller. If
// the generator yields a value, a RuntimeError is raised. If the
// generator raises any other exception, it is propagated to the
// caller. close() does nothing if the generator has already exited
// due to an exception or normal exit.
func (it *Generator) Close() (Object, error) {
	if it.Running {
		return nil, ExceptionNewf(ValueError, "generator already executing")
	}
	if it.done || it.Frame.Lasti == 0 {
		it.done = true
		return None, nil
	}
	_, err := it.throw(exceptionNew(GeneratorExit, nil))
	switch {
	case err == nil:
		return nil, ExceptionNewf(RuntimeError, "generator ignored GeneratorExit")
	case IsException(StopIteration, err), IsException(GeneratorExit, err):
		return None, nil
	}
	return nil, err
}

// Check interface is satisfied
var _ I_generator = (*Generator)(nil)
