# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import math
print("a,b,c".rsplit(",", 1), " a  b c ".rsplit(None, 1), " a  b c ".rsplit(), "a,b".rsplit(",", maxsplit=0), "".rsplit(","), "".rsplit(), " a b ".rsplit(maxsplit=0), "a--b--c".rsplit("--"))
print("a\tbc\td".expandtabs(), "a\tbc\nx\ty".expandtabs(4), "a\tb".expandtabs(tabsize=0))
print("abcab".rfind("ab"), "abcab".rindex("b", 0, 3), "héllo".rfind("l"), "abc".rfind("z"), "abc".rfind(""), "a.b.c".rpartition("."), "abc".rpartition("."))
print("abc".translate(str.maketrans("ab", "xy", "c")), "abc".translate({97: "ZZ", 98: None}), "abc".translate(str.maketrans({"a": "1", 98: 50})))
print("Hello World".istitle(), "Hello world".istitle(), "".istitle(), "a1".isidentifier(), "1a".isidentifier(), "".isidentifier(), "é".isascii(), "".isascii(), "a\n".isprintable(), "".isprintable())
print("prefix".removeprefix("pre"), "prefix".removesuffix("fix"), "x".removeprefix("y"), "Straße".casefold(), "{a} {b[0]}".format_map({"a": 1, "b": [2]}))
print("é€".encode(), "abc".encode("ascii"), "é".encode("latin-1"), "é€".encode("ascii", "replace"), "é€x".encode("ascii", errors="ignore"), b"\xc3\xa9".decode(), b"\xff".decode("latin-1"), b"a\xffb".decode("utf-8", "replace"), b"a\xff".decode(errors="ignore"), str(b"abc", "utf-8"), b"ab\x00".hex(), bytes.fromhex("6162 00"))
for f in ("é".encode, b"\xff".decode):
    try: f("ascii")
    except UnicodeError as e: print(type(e).__name__)
try: "a".encode("nope")
except LookupError as e: print(e)
for n in (0, 1, -1, 5, 255, 256, -128, -129, 2**70, -2**70, True):
    print(n, n.bit_length(), n.bit_count(), n.real, n.imag, n.numerator, n.denominator, n.conjugate(), n.as_integer_ratio(), n.is_integer(), end=" ")
    for size, order, signed in ((1, "big", True), (2, "little", True), (12, "big", False), (12, "little", True), (0, "big", False)):
        try:
            b = n.to_bytes(size, order, signed=signed); print(b, int.from_bytes(b, order, signed=signed) == n, end=" ")
        except OverflowError: print("OE", end=" ")
    print()
print((5).to_bytes(), int.from_bytes([1, 2]), int.from_bytes(b""), int.from_bytes(b"\xff", "big", signed=True), (3).to_bytes(length=2, byteorder="little"))
print(math.gcd(12, 18), math.gcd(), math.gcd(-4, 6, 0), math.lcm(4, 6), math.lcm(), math.lcm(3, 0, 5), math.gcd(2**100, 2**70 * 3), math.lcm(-2, 3))
print(math.comb(5, 2), math.comb(5, 6), math.comb(100, 50), math.comb(10**20, 3), math.perm(5, 2), math.perm(5), math.perm(3, 4), math.perm(10**20, 2), math.comb(5, 0), len(str(math.comb(5000, 2500))))
print(math.isqrt(17), math.isqrt(10**40), math.prod([1, 2, 3]), math.prod([2.5, 2]), math.prod([]), math.prod([2], start=5), math.prod(range(1, 25)))
print(math.isclose(1, 1 + 1e-10), math.isclose(1, 1.1), math.isclose(1, 1.1, rel_tol=0.2), math.isclose(0, 1e-12, abs_tol=1e-9), math.isclose(math.inf, math.inf), math.isclose(math.nan, math.nan))
print(math.inf, -math.inf, math.nan, math.tau, math.cbrt(27), math.exp2(10), math.dist((1, 2), (4, 6)), math.hypot(1, 2, 2), math.hypot(), math.hypot(3), math.remainder(7, 4), math.remainder(5, 4))
print(math.nextafter(1, 2), math.nextafter(0, -1), math.nextafter(1.0, 2.0, steps=5), math.nextafter(0.0, -1.0, steps=3), math.nextafter(1.0, 1.0, steps=3), math.ulp(1), math.ulp(0), math.ulp(1e300), math.ulp(math.inf), math.sumprod([1, 2], [3, 4]), math.sumprod([0.1] * 10, [1] * 10), math.sumprod([1.5, 2], [2, 3]))
for f, a in ((math.comb, (-1, 2)), (math.perm, (2, -1)), (math.isqrt, (-1,)), (math.gcd, (1.5,)), (math.dist, ((1,), (1, 2))), (math.remainder, (1, 0)), (math.exp2, (5000,)), (math.sumprod, ([1], []))):
    try: f(*a); print("no error")
    except Exception as e: print(type(e).__name__)
print((5).__divmod__(3), (5.5).__divmod__(2), (1.5).as_integer_ratio(), isinstance(2**70, int), type(2**70) is int, type(2**70).__name__)
class A: pass
a = A(); a.x = 1; print(vars(a), a.__dict__); a.__dict__["y"] = 2; print(a.y, A.__dict__.get("zz"))
s = {1, 2}; t = s; s |= {3}; s -= {1}; s ^= {2, 9}; print(sorted(t), t is s)
d = {"a": 1}; e = d; d |= {"b": 2}; d |= [("c", 3)]; print(e, e is d, {"a": 1}.items() & {("a", 1)}, {1: 2}.keys() | [3], {1: 2}.keys() ^ {1, 4}, {1: 2}.keys() <= {1, 2})
try: {} | [1]
except TypeError: print("TE")
print(frozenset([1, 2]) - {1}, frozenset([1]).union([2]), {1: 1}.keys() == {1}, frozenset([1]) == {1}, {frozenset([1]), frozenset([1])})
print(type(2**70)(5), {i for i in range(3)} | {7}, set(range(3)), dict.fromkeys(range(2), 0))
