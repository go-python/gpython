# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

a = [1, 2]; b = (3,)
print([*a, 3], (*a, 2), {*a, *b}, [*a, *b, *"xy"], (*a,), [*range(3), 9, *a])
print({**{"a": 1}, "b": 2, **{"a": 3}}, {"z": 0, **{}})
def f(*p, **k): return p, sorted(k.items())
print(f(*a, *b), f(1, *a, 2, x=1), f(**{"a": 1}, **{"b": 2}), f(*a, k=1, **{"b": 2}, c=3), f(k=1, *a), f(*a), f(**{"q": 1}), f(*a, **{"q": 1}), f(*a,), f(**{"q": 1},))
try: f(**{"a": 1}, **{"a": 2})
except TypeError as e: print("dup")
try: f(a=1, **{"a": 2})
except TypeError as e: print("dup")
try: f(**{1: 2}, a=1)
except TypeError as e: print("str")
try: f(*1, 2)
except TypeError as e: print("iter")
print(1_000, 0x_ff, 0b1_0, 1_0.5_0, 1e1_0, 0o1_7, int("1_000"), float("1_0.5"))
x: int = 3
y: "list[int]"
class C:
    q: int = 4
    r: str
c = C(); c.s: int = 5
print(x, C.q, hasattr(C, "r"), c.s)
if (n := 10) > 5: print(n)
if m := 3: print(m)
while (n := n - 4) > 0: print("w", n)
print([y2 := 5, y2 ** 2], y2, (z := 3), z)
def g():
    r = [last := i for i in range(4) if (sq := i * i) < 5]
    return r, last, sq
print(g())
print([t := i for i in range(3)], t, any((hit := v) > 1 for v in [1, 2, 3]), hit)
def h(): 
    total = 0
    return [total := total + v for v in [1, 2, 3]], total
print(h(), (lambda: (k := 4) + k)())
def deep(): return [[w := i + j for j in range(2)] for i in range(2)], w
print(deep())
d = {"a": 1}; print(d[(k := "a")], d[k2 := "a"], k, k2, f(v := 1, 2), v)
def ret(): return *a, 9
print(ret())
def yl(): yield *a, 9
print(list(yl()))
for i in *a, 7: print(i, end=" ")
print()
def kw(*, a, b=1, c, d=2): return a, b, c, d
print(kw(a=5, c=6))
try: kw(a=1)
except TypeError as e: print(e)
def dv(a, b=2, *r, c=3, **k): return a, b, r, c, k
print(dv(1), (lambda *, a, b=2: (a, b))(a=1))
bad = ["def f(a=1, b): pass", "lambda a=1, b: 0", "f(a=1, 2)", "f(**a, *b)", "f(**a, 2)", "x = *a", "*a", "[*a for a in b]", "{**a for a in b}", "(a.b := 1)", "x := 1", "1__0", "1_", "a, b: int = 1", "f() := 1", "[i := 0 for i in a]", "class A: z = [q := 1 for i in a]", "print(*a) = 1", "f(a=1, a=2)", "f(a=1, *b, a=2)", "(a, b): int", "0x_", "def f(a, a): pass", "f(x for x in a := b)"]
for s in bad:
    try: compile(s, "s", "exec"); print("NO ERROR", s)
    except SyntaxError: pass
exec("def many(*a): return len(a)\nprint(many(" + ",".join(["1"] * 300) + "))")
print({1, *()}, {*()}, [*{}], [*{"a": 1}], f"{[*a]} {(w2 := 5)} {w2:=5}")
class M:
    def keys(s): return ["a"]
    def __getitem__(s, k): return 7
print({**M()}, f(**M()), dict(M()))
print(f(*[1], **{}), f(*(i for i in range(3)), 9))
a, *b = [*a, 5, 6]; print(a, b)
*b, = 1, 2; print(b)
for x, in [(1,), (2,)]: print(x, end=" ")
for *a, in [(1, 2)]: print(a)
