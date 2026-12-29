d = {i: i for i in range(100)}
for i in range(90): del d[i]
d["x"] = 1; print(d, len(d))
print({"a": {"b": [1, 2]}}["a"]["b"][1], "x" "y")
t = [(2, "b"), (1, "z"), (2, "a")]; t.sort(); print(t, sorted(t, key=lambda p: p[1]))
print(f"{'a' 'b'}", f'{"x"}', f"{d['x']}", f"""{
 1 + 1}""", f"{10 != 9}", f"{(lambda x: x*2)(4)}", f"{3:{'>'}{5}}", f"a{1}b{2}c" "{d}")
print("%s %d %5.2f" % ("a", 3, 2.5), 5 in (1, 5), [i for i in range(10) if i % 2], 3 if 0 else 4)
exec("zz = 5"); print(zz); g = {"a": 1}; exec("b = a + 1", g); print(g["b"], eval("a*3", {"a": 4}))
class A:
    def __init__(s): s.x = 1
    def __eq__(s, o): return s.x == o.x
    def __hash__(s): return 1
    def __add__(s, o): return "plus"
    def __len__(s): return 3
    def __getitem__(s, i): return i * 2
    def __format__(s, spec): return "<" + spec + ">"
    @property
    def dub(s): return s.x * 2
    @staticmethod
    def st(): return "st"
    @classmethod
    def cl(c): return c.__name__
a = A(); print(a == A(), a + 1, len(a), a[4], f"{a:hoi}", a.dub, a.st(), a.cl(), A() in [A()])
class B(A):
    def __init__(self, *a, **k): super().__init__(); self.y = 2
    @classmethod
    def cl(cls): return "B" + super().cl()
print(B(1, z=2).x, B.cl(), super(B, B()).cl())
try: list.append = 1
except TypeError as e: print("TypeError")
print(True + 1, int("12") + 1, float("1.5"), str(12)[::-1], "abc" * 2, "a" < "b", not 1, 1 < 2 < 3, abs(-3), divmod(7, 2), pow(2, 5), chr(65), ord("a"), bin(5), hex(255))
i = 0
while True:
    i += 1
    if i == 3: continue
    if i > 5: break
else: print("nee")
print(i); x, *y = [1, 2, 3]; print(x, y)
import math; print(math.sqrt(16), math.floor(2.7), math.pi)
