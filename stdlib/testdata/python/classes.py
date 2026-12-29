class P:
    def __init__(s, x, y=0): s.x, s.y = x, y
    def __eq__(s, o): return isinstance(o, P) and s.x == o.x
    def __lt__(s, o): return s.x < o.x
    def __repr__(s): return "P(%d)" % s.x
    def __bool__(s): return s.x > 0
    def __contains__(s, v): return v == s.x
    def __call__(s, v): return v + s.x
    def __iter__(s): return iter([s.x, s.y])
    def __mul__(s, o): return P(s.x * o)
    def __rmul__(s, o): return P(s.x * o * 10)
    def __iadd__(s, o): s.x += o; return s
    def __neg__(s): return P(-s.x)
    def __setitem__(s, k, v): s.y = (k, v)
    def __delitem__(s, k): s.y = k
    def __enter__(s): print("in"); return s
    def __exit__(s, *a): print("uit", a[0] is None); return True
a, b = P(1), P(2)
print(a == b, a != b, a == P(1), a < b, sorted([b, a]), max(a, b), bool(P(0)), 1 in a, a(4), list(a), a * 3, 3 * a, -a, a == 1, 1 == a, a != 1)
a += 5; a["k"] = 1; print(a, a.y); del a[3]; print(a.y, [P(1), P(2)].index(P(2)), P(9) in [1, P(9)])
with P(3) as p: print(p); raise ValueError("x")
class Lijst(Exception): pass
class Sub(Lijst):
    def __str__(s): return "sub!"
for E in (Lijst, Sub, KeyError):
    try: raise E("hoi", 2)
    except (Lijst, KeyError) as e: print(type(e).__name__, e, e.args, isinstance(e, Lijst), repr(e))
try:
    try: raise Sub
    except ValueError: print("nee")
    finally: print("eind")
except Lijst as e: print("ja", e)
try: {}["k"]
except KeyError as e: print(e, repr(e))
try: a.bestaatniet
except AttributeError as e: print("attr")
class T:
    def __init__(self): self._t = 20
    @property
    def temp(self): return self._t
    @temp.setter
    def temp(self, v):
        if v > 100: raise ValueError("te heet")
        self._t = v
t = T(); t.temp = 50; print(t.temp)
try: t.temp = 500
except ValueError as e: print(e)
class X:
    n = 0
    lijst = []
class Y(X): pass
class Z(Y, P):
    def __init__(self): P.__init__(self, 4); super().__init__(8)
Y.n = 4; print(X.n, Y.n, Y.lijst, Y().n, Z().x, X.__name__, type(Y()).__name__, Y().__class__.__name__, hasattr(Y(), "q"), getattr(Y(), "q", 3), str(P).startswith("<class"), X() == X(), type(1) == int, type("a") is str, print == print, isinstance(True, int), isinstance(2**100, int), isinstance(1, (str, int)), issubclass(KeyError, Exception), issubclass(bool, int))
def teller():
    n = 0
    def plus():
        nonlocal n; n += 1; return n
    return plus
c = teller(); c(); print(c())
def fib(n): return n if n < 2 else fib(n-1) + fib(n-2)
print(fib(15), sum(x*x for x in range(5)), {x % 3 for x in range(9)} == {0, 1, 2}, "%s" % None, "é€".upper(), len("é€"), "é€"[1])
print(1 == 1.0, None == 0, [] == (), (1, 2) == (1, 2), not None, "a" == 1, [1] != [1], {} == {}, print is print)
try: 1 < "a"
except TypeError: print("TE")
assert True; x = 5; del x
try: x
except NameError: print("NE")
print("""a
b""", 'x\ty', 0x1f, 0b11, 2, 1e3, 5 // 2.0, 2 ** 0.5)
g = [[0] * 3 for _ in range(2)]; g[0][1] = 5; print(g); print("-" * 10, end=""); print()
for i, (p, q) in enumerate([(1, 2), (3, 4)]): print(i, p, q)
