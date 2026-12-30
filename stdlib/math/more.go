// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Functions that were added to the math module after Python 3.4

package math

import (
	"math"
	"math/big"

	"github.com/donseba/gpython/py"
)

func limitsOf(self py.Object) *py.Limits {
	if module, ok := self.(*py.Module); ok && module != nil {
		return py.ContextLimits(module.Context)
	}
	return nil
}

// toBig returns the value of an int, or of an object with __index__.
func toBig(v py.Object) (*big.Int, error) {
	if x, ok := v.(*py.BigInt); ok {
		return (*big.Int)(x), nil
	}
	x, err := py.Index(v)
	if err != nil {
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
	}
	return big.NewInt(int64(x)), nil
}

func fromBig(x *big.Int) py.Object { return (*py.BigInt)(x).MaybeInt() }

func math_gcd(self py.Object, args py.Tuple) (py.Object, error) {
	res := new(big.Int)
	for _, arg := range args {
		x, err := toBig(arg)
		if err != nil {
			return nil, err
		}
		res.GCD(nil, nil, res, new(big.Int).Abs(x))
	}
	return fromBig(res), nil
}

func math_lcm(self py.Object, args py.Tuple) (py.Object, error) {
	limits := limitsOf(self)
	res := big.NewInt(1)
	for _, arg := range args {
		x, err := toBig(arg)
		if err != nil {
			return nil, err
		}
		if x.Sign() == 0 {
			res.SetInt64(0)
		}
		if res.Sign() == 0 {
			continue
		}
		if err := limits.Int(int64(res.BitLen() + x.BitLen())); err != nil {
			return nil, err
		}
		x = new(big.Int).Abs(x)
		gcd := new(big.Int).GCD(nil, nil, res, x)
		res.Mul(res, x.Quo(x, gcd))
	}
	return fromBig(res), nil
}

func math_isqrt(self py.Object, arg py.Object) (py.Object, error) {
	x, err := toBig(arg)
	if err != nil {
		return nil, err
	}
	if x.Sign() < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "isqrt() argument must be nonnegative")
	}
	return fromBig(new(big.Int).Sqrt(x)), nil
}

// choose calculates n*(n-1)*...*(n-k+1), and divides it by k! for comb.
func choose(self py.Object, name string, n, k *big.Int, divide bool) (py.Object, error) {
	if n.Sign() < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "n must be a non-negative integer")
	}
	if k.Sign() < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "k must be a non-negative integer")
	}
	rest := new(big.Int).Sub(n, k)
	if rest.Sign() < 0 {
		return py.Int(0), nil
	}
	if divide && rest.Cmp(k) < 0 {
		k = rest
	}
	if !k.IsInt64() {
		return nil, py.ExceptionNewf(py.OverflowError, "%s() arguments are too large", name)
	}

	// Count the memory of the result before calculating it
	limits := limitsOf(self)
	count := float64(k.Int64())
	size := count * float64(n.BitLen())
	if divide && count > 0 {
		// comb(n, k) < (n*e/k)**k
		size = math.Min(size, count*(float64(n.BitLen())-math.Log2(count)+math.Log2E))
	}
	if err := limits.Int(int64(math.Min(size, 1<<62))); err != nil {
		return nil, err
	}

	res := big.NewInt(1)
	factor := new(big.Int).Set(n)
	one, divisor := big.NewInt(1), new(big.Int)
	items := 0
	for i := int64(1); i <= k.Int64(); i++ {
		if err := limits.NextItem(&items); err != nil {
			return nil, err
		}
		res.Mul(res, factor)
		factor.Sub(factor, one)
		if divide {
			res.Quo(res, divisor.SetInt64(i))
		}
	}
	return fromBig(res), nil
}

func math_comb(self py.Object, args py.Tuple) (py.Object, error) {
	var nObj, kObj py.Object
	if err := py.UnpackTuple(args, nil, "comb", 2, 2, &nObj, &kObj); err != nil {
		return nil, err
	}
	n, err := toBig(nObj)
	if err != nil {
		return nil, err
	}
	k, err := toBig(kObj)
	if err != nil {
		return nil, err
	}
	return choose(self, "comb", n, k, true)
}

func math_perm(self py.Object, args py.Tuple) (py.Object, error) {
	var nObj, kObj py.Object = nil, py.None
	if err := py.UnpackTuple(args, nil, "perm", 1, 2, &nObj, &kObj); err != nil {
		return nil, err
	}
	if kObj == py.None {
		return math_factorial(self, nObj)
	}
	n, err := toBig(nObj)
	if err != nil {
		return nil, err
	}
	k, err := toBig(kObj)
	if err != nil {
		return nil, err
	}
	return choose(self, "perm", n, k, false)
}

// each calls fn for the items of iterable, and stops when the script has to stop.
func each(limits *py.Limits, iterable py.Object, fn func(item py.Object) error) error {
	items := 0
	var failure error
	err := py.Iterate(iterable, func(item py.Object) bool {
		if failure = limits.NextItem(&items); failure == nil {
			failure = fn(item)
		}
		return failure != nil
	})
	if failure != nil {
		return failure
	}
	return err
}

func math_prod(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var iterable, start py.Object = nil, py.Int(1)
	if err := py.ParseTupleAndKeywords(args, kwargs, "O|$O:prod", []string{"iterable", "start"}, &iterable, &start); err != nil {
		return nil, err
	}
	limits := limitsOf(self)
	err := each(limits, iterable, func(item py.Object) error {
		err := limits.Mul(start, item)
		if err == nil {
			start, err = py.Mul(start, item)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return start, nil
}

// floats returns the numbers in a sequence.
func floats(limits *py.Limits, iterable py.Object) ([]float64, error) {
	var out []float64
	err := each(limits, iterable, func(item py.Object) error {
		x, err := py.FloatAsFloat64(item)
		out = append(out, x)
		return err
	})
	return out, err
}

// sumPrecision is enough to add products of floats of a usual size without rounding.
const sumPrecision = 512

// sumOfProducts returns the sum of a[i]*b[i], rounded once.
func sumOfProducts(a, b []float64) *big.Float {
	sum := new(big.Float).SetPrec(sumPrecision)
	product, x, y := new(big.Float).SetPrec(sumPrecision), new(big.Float), new(big.Float)
	for i := range a {
		sum.Add(sum, product.Mul(x.SetFloat64(a[i]), y.SetFloat64(b[i])))
	}
	return sum
}

// length returns the length of a vector.
func length(coordinates []float64) (py.Object, error) {
	nan := false
	for _, x := range coordinates {
		if math.IsInf(x, 0) {
			return py.Float(math.Inf(1)), nil
		}
		nan = nan || math.IsNaN(x)
	}
	if nan {
		return py.Float(math.NaN()), nil
	}
	sum := sumOfProducts(coordinates, coordinates)
	res, _ := sum.Sqrt(sum).Float64()
	if math.IsInf(res, 0) {
		return nil, ERANGE
	}
	return py.Float(res), nil
}

func math_dist(self py.Object, args py.Tuple) (py.Object, error) {
	var pObj, qObj py.Object
	if err := py.UnpackTuple(args, nil, "dist", 2, 2, &pObj, &qObj); err != nil {
		return nil, err
	}
	p, err := floats(limitsOf(self), pObj)
	if err != nil {
		return nil, err
	}
	q, err := floats(limitsOf(self), qObj)
	if err != nil {
		return nil, err
	}
	if len(p) != len(q) {
		return nil, py.ExceptionNewf(py.ValueError, "both points must have the same number of dimensions")
	}
	for i := range p {
		p[i] -= q[i]
	}
	return length(p)
}

func math_sumprod(self py.Object, args py.Tuple) (py.Object, error) {
	var pObj, qObj py.Object
	if err := py.UnpackTuple(args, nil, "sumprod", 2, 2, &pObj, &qObj); err != nil {
		return nil, err
	}
	limits := limitsOf(self)
	var lists [2]py.Tuple
	allFloats, hasFloat := true, false
	for i, obj := range []py.Object{pObj, qObj} {
		err := each(limits, obj, func(item py.Object) error {
			lists[i] = append(lists[i], item)
			switch x := item.(type) {
			case py.Float:
				hasFloat = true
				allFloats = allFloats && !math.IsInf(float64(x), 0) && !math.IsNaN(float64(x))
			case py.Int:
				allFloats = allFloats && -1<<53 <= x && x <= 1<<53
			default:
				allFloats = false
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	p, q := lists[0], lists[1]
	if len(p) != len(q) {
		return nil, py.ExceptionNewf(py.ValueError, "Inputs are not the same length")
	}
	if allFloats && hasFloat {
		a, err := floats(limits, p)
		if err != nil {
			return nil, err
		}
		b, err := floats(limits, q)
		if err != nil {
			return nil, err
		}
		res, _ := sumOfProducts(a, b).Float64()
		return py.Float(res), nil
	}
	var sum py.Object = py.Int(0)
	items := 0
	for i := range p {
		if err := limits.NextItem(&items); err != nil {
			return nil, err
		}
		if err := limits.Mul(p[i], q[i]); err != nil {
			return nil, err
		}
		product, err := py.Mul(p[i], q[i])
		if err != nil {
			return nil, err
		}
		if sum, err = py.Add(sum, product); err != nil {
			return nil, err
		}
	}
	return sum, nil
}

func math_isclose(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var aObj, bObj, relObj, absObj py.Object = nil, nil, py.Float(1e-9), py.Float(0)
	if err := py.ParseTupleAndKeywords(args, kwargs, "OO|$OO:isclose", []string{"a", "b", "rel_tol", "abs_tol"}, &aObj, &bObj, &relObj, &absObj); err != nil {
		return nil, err
	}
	var values [4]float64
	for i, obj := range []py.Object{aObj, bObj, relObj, absObj} {
		var err error
		if values[i], err = py.FloatAsFloat64(obj); err != nil {
			return nil, err
		}
	}
	a, b, rel, abs := values[0], values[1], values[2], values[3]
	if rel < 0 || abs < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "tolerances must be non-negative")
	}
	if a == b {
		return py.True, nil
	}
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return py.False, nil
	}
	diff := math.Abs(a - b)
	return py.NewBool(diff <= math.Abs(rel*b) || diff <= math.Abs(rel*a) || diff <= abs), nil
}

func math_cbrt(self py.Object, arg py.Object) (py.Object, error) {
	x, err := py.FloatAsFloat64(arg)
	return py.Float(math.Cbrt(x)), err
}

func math_exp2(self py.Object, arg py.Object) (py.Object, error) {
	x, err := py.FloatAsFloat64(arg)
	if err != nil {
		return nil, err
	}
	res := math.Exp2(x)
	if math.IsInf(res, 0) && !math.IsInf(x, 0) {
		return nil, ERANGE
	}
	return py.Float(res), nil
}

func math_remainder(self py.Object, args py.Tuple) (py.Object, error) {
	var xObj, yObj py.Object
	if err := py.UnpackTuple(args, nil, "remainder", 2, 2, &xObj, &yObj); err != nil {
		return nil, err
	}
	x, err := py.FloatAsFloat64(xObj)
	if err != nil {
		return nil, err
	}
	y, err := py.FloatAsFloat64(yObj)
	if err != nil {
		return nil, err
	}
	res := math.Remainder(x, y)
	if math.IsNaN(res) && !math.IsNaN(x) && !math.IsNaN(y) {
		return nil, EDOM
	}
	return py.Float(res), nil
}

func math_nextafter(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var xObj, yObj, stepsObj py.Object = nil, nil, py.None
	if err := py.ParseTupleAndKeywords(args, kwargs, "OO|$O:nextafter", []string{"x", "y", "steps"}, &xObj, &yObj, &stepsObj); err != nil {
		return nil, err
	}
	x, err := py.FloatAsFloat64(xObj)
	if err != nil {
		return nil, err
	}
	y, err := py.FloatAsFloat64(yObj)
	if err != nil {
		return nil, err
	}
	if stepsObj == py.None {
		return py.Float(math.Nextafter(x, y)), nil
	}
	steps, err := toBig(stepsObj)
	if err != nil {
		return nil, err
	}
	if steps.Sign() < 0 {
		return nil, py.ExceptionNewf(py.ValueError, "steps must be a non-negative integer")
	}
	if math.IsNaN(x) || math.IsNaN(y) {
		return py.Float(math.NaN()), nil
	}
	// Number the floats, so that the next one has the next number
	number := func(f float64) *big.Int {
		if n := int64(math.Float64bits(math.Abs(f))); math.Signbit(f) {
			return big.NewInt(-n)
		} else {
			return big.NewInt(n)
		}
	}
	from, to := number(x), number(y)
	distance := new(big.Int).Sub(to, from)
	if steps.CmpAbs(distance) >= 0 {
		return py.Float(y), nil
	}
	if distance.Sign() < 0 {
		steps = new(big.Int).Neg(steps)
	}
	if n := from.Add(from, steps).Int64(); n < 0 {
		return py.Float(-math.Float64frombits(uint64(-n))), nil
	} else {
		return py.Float(math.Float64frombits(uint64(n))), nil
	}
}

func math_ulp(self py.Object, arg py.Object) (py.Object, error) {
	x, err := py.FloatAsFloat64(arg)
	if err != nil {
		return nil, err
	}
	x = math.Abs(x)
	switch {
	case math.IsNaN(x) || math.IsInf(x, 0):
		return py.Float(x), nil
	case x == math.MaxFloat64:
		return py.Float(x - math.Nextafter(x, 0)), nil
	}
	return py.Float(math.Nextafter(x, math.Inf(1)) - x), nil
}

func moreMethods() []*py.Method {
	return []*py.Method{
		py.MustNewMethod("cbrt", math_cbrt, 0, "cbrt(x) -> the cube root of x"),
		py.MustNewMethod("comb", math_comb, 0, "comb(n, k) -> the number of ways to choose k items from n items, without order"),
		py.MustNewMethod("dist", math_dist, 0, "dist(p, q) -> the distance between two points"),
		py.MustNewMethod("exp2", math_exp2, 0, "exp2(x) -> 2 to the power x"),
		py.MustNewMethod("gcd", math_gcd, 0, "gcd(*integers) -> the greatest common divisor"),
		py.MustNewMethod("isclose", math_isclose, 0, "isclose(a, b, *, rel_tol=1e-09, abs_tol=0.0) -> whether a and b are almost equal"),
		py.MustNewMethod("isqrt", math_isqrt, 0, "isqrt(n) -> the square root of n, rounded down to an int"),
		py.MustNewMethod("lcm", math_lcm, 0, "lcm(*integers) -> the least common multiple"),
		py.MustNewMethod("nextafter", math_nextafter, 0, "nextafter(x, y, *, steps=None) -> the next float after x in the direction of y"),
		py.MustNewMethod("perm", math_perm, 0, "perm(n, k=None) -> the number of ways to choose k items from n items, with order"),
		py.MustNewMethod("prod", math_prod, 0, "prod(iterable, *, start=1) -> all values multiplied"),
		py.MustNewMethod("remainder", math_remainder, 0, "remainder(x, y) -> the difference between x and the closest multiple of y"),
		py.MustNewMethod("sumprod", math_sumprod, 0, "sumprod(p, q) -> the sum of p[0]*q[0], p[1]*q[1], ..."),
		py.MustNewMethod("ulp", math_ulp, 0, "ulp(x) -> the value of the least significant bit of x"),
	}
}
