print("%5s|%-5s|%05d|%x|%.3f|%%|%r|%s" % ("a", "b", 42, 255, 3.14159, "q", [1, 'a']), "%d" % 3.7, "%s en %s" % (1, None), "%(a)s-%(b)03d" % {"a": 1, "b": 2}, "%c%c" % (65, "b"), "%e" % 12.5, "%g" % 0.5, "%+d" % 3, "%s" % (1,), "%i" % 3, "%*d" % (4, 2))
for f in (lambda: "%d" % "a", lambda: "%s %s" % 1, lambda: "%s" % (1, 2)):
    try: f()
    except TypeError as e: print("TypeError")
import random, math, time
random.seed(3)
r = [random.randint(1, 6) for _ in range(500)]; print(min(r), max(r), set(r) == {1, 2, 3, 4, 5, 6})
random.seed(3); print(r == [random.randint(1, 6) for _ in range(500)], 0 <= random.random() < 1, random.choice("abc") in "abc", random.choice([5]))
l = list(range(20)); random.shuffle(l); print(sorted(l) == list(range(20)), len(set(random.sample(l, 5))), len(random.choices(l, k=30)), random.choices("ab", [0, 1]), random.randrange(0, 10, 5) in (0, 5), 1 <= random.uniform(1, 2) <= 2)
for f in (lambda: random.choice([]), lambda: random.randint(2, 1), lambda: random.sample([1], 2)):
    try: f()
    except (IndexError, ValueError) as e: print(type(e).__name__)
def gen():
    try: yield 1; yield 2
    finally: print("dicht")
for x in gen(): print(x)
def fout():
    raise ValueError("diep")
try: list(map(lambda v: fout(), [1]))
except ValueError as e: print("map", e)
try:
    for x in (fout() for _ in range(2)): pass
except ValueError as e: print("gen", e)
s = "hallo"; print(s[1:3], s[-1], s.replace("l", "L"), s.find("z"), s.count("l"), s.startswith("ha"), s.endswith("x"), " x ".strip(), "a b  c".split(), "x" in s, s * 2)
print(int("0x1f", 16), int(3.9), int("-5"), str(3.0), float("1e3"), int(" 7 "), hex(16), oct(8), chr(8364), ord("€"))
print([1, 2, 3][-1], [1, 2, 3][5:], (1, 2)[0], list("abc"), tuple([1]), [x for y in [[1], [2]] for x in y], list(range(10, 0, -3)), 5 in range(10), range(3), len(range(0, 10, 3)))
a, (b, c) = 1, (2, 3); a, b = b, a; print(a, b, c); x = y = 4; print(x is y, x if x > 3 else y)
z = [1, 2, 3, 4]; z[1:3] = [9]; print(z); del z[0]; print(z); del z[:]; print(z)
def kw(a, b=2, *c, d=4, **e): return (a, b, c, d, e)
print(kw(1), kw(1, 3, 5, d=6, z=7), kw(b=1, a=2))
try: kw()
except TypeError: print("TypeError")
print(sorted(["b", "A", "c"], key=str.lower), sorted([3, 1], reverse=True), sorted({"b": 1, "a": 2}.items(), key=lambda t: t[1]), sum([[1], [2]], []), sum([0.1] * 3), abs(-2.5), max("abc"), min(3, 1.5))
print(repr("\x00\u20ac'"), "a\\b", 'tab\t', ascii("é"), "\u00e9", str([1.0, "x"]), str({"a": (1,)})) if False else print("-")
print(0.1 * 3, 1e-7, 123456789.123, 1.0 / 3, 2 / 1, 1e22, 1.5e300 * 10, float("inf"), -float("inf"), float("nan"), 3.0 == 3, 10 % 3.5, 2.5 // 1, -7 / 2, 1e5, 12345678901234567890.0)
print(math.ceil(1.2), math.sin(0), math.pow(2, 3), isinstance(time.time(), float))
