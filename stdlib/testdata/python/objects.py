# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

def g():
    x = yield 1
    return (x, 5)
def h():
    r = yield from g()
    print("r", r)
    try:
        yield from g()
    except ValueError as e:
        print("caught", e)
        yield 9
a = h()
print(next(a))
try: print(a.send(7))
except StopIteration: print("stop")
print(a.throw(ValueError("q")))
print(list(a), next(a, "end"))
def c():
    try:
        yield 1
    finally:
        print("cleanup")
def d():
    try: yield from c()
    except GeneratorExit: print("exit"); raise
x = d(); next(x); x.close(); x.close(); print(next(x, "done"))
def bad():
    try: yield 1
    except GeneratorExit: yield 2
x = bad(); next(x)
try: x.close()
except RuntimeError as e: print(e)
x = c()
try: x.throw(KeyError)
except KeyError as e: print(repr(e), next(x, "z"))
def e1():
    yield 1
    raise ValueError("boom")
x = e1(); next(x)
try: next(x)
except ValueError as e: print(e)
print(next(x, "after"))
def rer():
    try: raise KeyError("k")
    except KeyError:
        yield 1
        raise
x = rer(); next(x)
try: next(x)
except KeyError as e: print(repr(e))
class P:
    def __init__(s, x, y): s.x, s.y = x, y
    def __eq__(s, o): return isinstance(o, P) and (s.x, s.y) == (o.x, o.y)
    def __hash__(s): return hash((s.x, s.y))
    def __repr__(s): return "P(%d,%d)" % (s.x, s.y)
d = {P(1, 2): "a", P(2, 1): "b"}
print(d[P(1, 2)], P(2, 1) in d, P(3, 3) in d, {P(1, 1), P(1, 1), P(1, 2)}, {(P(1, 1), 2): 3}[(P(1, 1), 2)])
del d[P(1, 2)]
print(d, len(d))
class Same:
    def __init__(s, n): s.n = n
    def __hash__(s): return 1
    def __eq__(s, o): return s.n == o.n
s = {Same(i % 7) for i in range(100)}
print(len(s)); s.discard(Same(3)); print(len(s), Same(3) in s, Same(4) in s)
class E:
    def __eq__(s, o): return True
try: {E()}
except TypeError as e: print(e)
print({frozenset([1, 2]): 1}[frozenset([2, 1])], frozenset([1]) | {2}, type(frozenset([1]) & {1}).__name__, frozenset({frozenset({1})}) == {frozenset({1})})
print(hash(5), hash(5.0), hash(-1), hash(2**61), hash(1.5), hash((1, 2, 3)), hash(True), hash(10**30), hash(float("inf")), hash(()), hash(1e300))
class D:
    def __set_name__(s, o, n): s.n = "_" + n
    def __get__(s, o, t): return s if o is None else getattr(o, s.n, "unset")
    def __set__(s, o, v):
        if v < 0: raise ValueError("neg")
        setattr(o, s.n, v)
    def __delete__(s, o): delattr(o, s.n)
class A:
    v = D(); w = D()
a = A(); print(a.v); a.v = 3; a.w = 4; print(a.v, a.w, a.__dict__); del a.v; print(a.v, type(A.v).__name__)
try: a.v = -1
except ValueError as e: print(e)
class N:
    def __get__(s, o, t): return "nd"
class B: x = N()
b = B(); print(b.x, B.x); b.x = 5; print(b.x)
def f(): "doc"; return 1
class C:
    "cdoc"
    def m(s): "mdoc"
print(f.__doc__, C.__doc__, C().m.__doc__, C.m.__doc__, (lambda: "x").__doc__, C().m.__name__, C().__doc__)
try:
    try: 1/0
    except ZeroDivisionError as e: raise ValueError("v") from e
except ValueError as e: print(repr(e.__cause__), repr(e.__context__), e.__suppress_context__)
try:
    try: 1/0
    except ZeroDivisionError as e: {}["x"]
except KeyError as e: print(repr(e.__cause__), repr(e.__context__), e.__suppress_context__)
try:
    try: 1/0
    except ZeroDivisionError as e: raise ValueError from None
except ValueError as e: print(repr(e.__cause__), repr(e.__context__), e.__suppress_context__, e.__traceback__ is not None)
try: raise ValueError from 3
except TypeError as e: print(e)
e = ValueError(1); e.add_note("n"); print(e.__notes__, e.with_traceback(None) is e)
class I(Exception):
    def __init__(s): s.q = 4
try: raise I
except I as e: print(e.q)
print({"a": 1} | {"b": 2}, dict.fromkeys("ab", 0), {"a": 1}.keys() & {"a", "b"}, {"a": 1}.keys() - ["a"], {"a": 1}.items() == {("a", 1)}, {"a": 1}.keys() == {"a": 3}.keys())
d = q = {"a": 1}; d |= {"b": 2}; print(q)
d = q = {1, 2}; d &= {2}; print(q)
s = {1, 2, 3}; s.intersection_update([1, 2], [2]); print(s); s.difference_update([2]); print(s); s.symmetric_difference_update([4]); print(s)
class Q:
    z = 1
    def __init__(s): s.y = 2
    def m(s): pass
print([n for n in dir(Q()) if n[0] != "_"], [n for n in dir(Q) if n[0] != "_"])
def loc(a, b=2):
    c = 3
    return dir()
print(loc(1), "Q" in dir(), "sqrt" in dir(__import__("math")))
print([n for n in dir({}) if n[0] != "_"])
x = [1]; y = x; print(id(x) == id(y), id(x) == id([1]), id(None) == id(None), id("a") == id("a"))
print("append" in dir([]), "__len__" in dir([]), "__add__" in dir(1), "__call__" in dir(Q()))
