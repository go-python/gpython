naam = "Steen"
n = 27
print(f"{naam} heeft {n} delen", f"{n:>6}|{n:<6}|{n:^6}|{n:06d}|{n:+}|{n:x}|{n:#b}")
print(f"{3.14159:.2f} {1234567.891:,.1f} {0.256:.1%} {1e20} {1e16} {1e15} {0.0001} {0.00001} {n=} {naam!r:>10} {{x}}")
b = 8
print(f"{naam:>{b}}|{naam:*^{b+3}}|" 'plat' f'{n + 1}' f"{[x*2 for x in range(3)]} {({'a':1})['a']}")
print("{} {}".format(1, "a"), "{1} {0}".format(1, 2), "{a[0]} {b}".format(a=[5], b=3), "{:>5}{:<5}|".format("x", 3))
print(rf"\n{n}", f"\t{n}\n--", f"{n!s}", f"{'ja' if n > 3 else 'nee'}", f"{1:,}", f"{1234567:_}", f"{1234567:015,}")
print(format(3.0, "g"), format(12345.678, "e"), format("ab", ".1"), format(255, "X"), format(True), format(1.5), f"{-5:05d}", f"{2.0:.3}")
d = {1: "a", "b": 2, (1, 2): [3], 2.5: None, True: "t"}
print(d, d[1], d[1.0], d[(1, 2)], len(d))
d["z"] = 1; d["y"] = 2; del d["b"]; print(d, list(d), list(d.values()), list(d.items()), d.keys())
print(d.pop("z"), d.pop("q", 7), d.get("q"), d.setdefault("k", 5), d.popitem(), d)
for k, v in {"x": 1, "y": 2}.items(): print(k, v)
print({k: k*k for k in range(5)}, dict([(1, 2), (3, 4)]), dict(a=1, b=2), {"a": 1} == {"a": 1.0})
e = {"a": 1}; e.update({"b": 2}, c=3); print(e, "a" in e, 1 in e, sorted(e), max(e, key=lambda q: e[q]))
l = [3, 1, 2]
l.append(9); l.insert(0, 7); l.remove(1); print(l, l.pop(), l.pop(0), l, l.index(2), l.count(3))
l.extend(range(3)); l.reverse(); print(l, l.copy(), sorted(l, reverse=True), list(reversed(l)))
l.sort(); print(l, min(l), max(l), sum(l), l[1:3], l[::-1], [1, 2] < [1, 3], (1, 2) + (3,), (1,), ())
l += [5]; l *= 2; print(l)
s = {3, 1, 2}; s.add(4); s.discard(9); s.remove(1)
print(sorted(s), sorted(s & {2, 3}), sorted(s | {8}), sorted(s - {2}), sorted(s ^ {2, 9}), {1, 2} == {2, 1}, set(), {(1, 2)}, 3 in s, s >= {2})
print(round(2.5), round(3.5), round(2.567, 2), round(2.675, 2), round(1234, -2), round(-1.5), round(25, -1), round(35, -1), round(0.5), round(5.0))
print("Hallo wereld".title(), "abc".upper(), "a,b,c".split(","), "-".join(["a", "b"]), "abc".center(9, "*"), "x".ljust(3) + "|", "7".zfill(3), "-7".zfill(4))
print("abc".isalpha(), "12".isdigit(), "a1".isalnum(), "hoi daar".capitalize(), "aXb".swapcase(), "a\nb".splitlines(), "abcabc".rfind("b"), "a=b=c".partition("="), "abc".index("c"))
class Dier:
    aantal = 0
    def __init__(self, naam): self.naam = naam; Dier.aantal += 1
    def geluid(self): return "?"
    def __str__(self): return f"{self.naam} zegt {self.geluid()}"
class Hond(Dier):
    def __init__(self, naam, kleur):
        super().__init__(naam); self.kleur = kleur
    def geluid(self): return "woef" + super().geluid()
    def __repr__(self): return "Hond(" + repr(self.naam) + ")"
h = Hond("Bas", "bruin"); print(h, [h], f"{h}", f"{h!r}", isinstance(h, Dier), issubclass(Hond, Dier), Dier.aantal, {h: 1}[h])
class Fout(Exception):
    def __init__(self, m): super().__init__(m); self.m = m
try: raise Fout("stuk")
except Fout as x: print(x, x.m)
for f in (lambda: {}["x"], lambda: {[]: 1}, lambda: [].pop(), lambda: [1].remove(2), lambda: int("a"), lambda: 1/0, lambda: [1].index(5), lambda: "a" + 1, lambda: "{".format(), lambda: f"{1:s}", lambda: super(), lambda: max([])):
    try: f()
    except Exception as x: print(type(x).__name__)
a = [1]; a.append(a); print(a); q = {}; q["q"] = q; print(q)
print(callable(print), callable(3), callable(Hond), callable(h), list(iter(iter([1, 2, 0]).__next__, 0)))
print(str(1/3), 0.1+0.2, 1e100, -0.0, 100.0, 5e-324, 2**100, 7//2, -7//2, -7 % 3, 2**-1, 10**20)
print([1, [2, (3, {4: 5})]], ["a'b", 'a"b', "a\n"], [None, True, 1.0], b"ab\x00", bytes(3))
print(*[1, 2], sep="-", end="!\n"); print(list(zip([1, 2], "ab")), list(enumerate("ab", 1)), list(map(str, [1, 2])), list(filter(None, [0, 1])), any([0, 1]), all([]))
def f(*args, **kw): return args, sorted(kw.items())
print(f(1, *[2], x=1, **{"y": 2}))
def g():
    for i in range(3): yield i
print(list(g()))
