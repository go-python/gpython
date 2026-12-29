// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package random provides the implementation of the python's 'random' module.
//
// The numbers after seed() are always the same, but not the ones of CPython.
package random

import (
	"math/rand"
	"time"

	"github.com/go-python/gpython/py"
)

func init() {
	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name: "random",
			Doc:  "Random numbers",
		},
		Methods: []*py.Method{
			py.MustNewMethod("choice", choice, 0, "choice(seq) -> a random value of a sequence that is not empty"),
			py.MustNewMethod("choices", choices, 0, "choices(population, weights=None, k=1) -> a list of k random values, which can be the same"),
			py.MustNewMethod("randint", randint, 0, "randint(a, b) -> a random int from a to b, including both"),
			py.MustNewMethod("random", random, 0, "random() -> a random float from 0.0 to 1.0, without 1.0"),
			py.MustNewMethod("randrange", randrange, 0, "randrange(stop) or randrange(start, stop[, step]) -> a random value of the range"),
			py.MustNewMethod("sample", sample, 0, "sample(population, k) -> a list of k random values, all from a different position"),
			py.MustNewMethod("seed", seed, 0, "seed(a=None) -> start again, with the same numbers for the same a"),
			py.MustNewMethod("shuffle", shuffle, 0, "shuffle(list) -> change the order of the list"),
			py.MustNewMethod("uniform", uniform, 0, "uniform(a, b) -> a random float from a to b"),
		},
	})
}

var generatorType = py.NewType("generator", "The state of the random module")

// generator is the state of a module, so every context has its own.
type generator struct{ *rand.Rand }

func (g *generator) Type() *py.Type { return generatorType }

func newGenerator(seed int64) *generator { return &generator{rand.New(rand.NewSource(seed))} }

const generatorName = "_generator"

func state(self py.Object) *generator {
	globals := self.(*py.Module).Globals
	g, ok := globals[generatorName].(*generator)
	if !ok {
		g = newGenerator(time.Now().UnixNano())
		globals[generatorName] = g
	}
	return g
}

func seed(self py.Object, args py.Tuple) (py.Object, error) {
	var a py.Object = py.None
	if err := py.UnpackTuple(args, nil, "seed", 0, 1, &a); err != nil {
		return nil, err
	}
	n := time.Now().UnixNano()
	if a != py.None {
		text, err := py.ReprAsString(a)
		if err != nil {
			return nil, err
		}
		// FNV-1a
		hash := uint64(14695981039346656037)
		for i := 0; i < len(text); i++ {
			hash = (hash ^ uint64(text[i])) * 1099511628211
		}
		n = int64(hash)
	}
	self.(*py.Module).Globals[generatorName] = newGenerator(n)
	return py.None, nil
}

func random(self py.Object) (py.Object, error) {
	return py.Float(state(self).Float64()), nil
}

func uniform(self py.Object, args py.Tuple) (py.Object, error) {
	var a, b py.Object
	if err := py.UnpackTuple(args, nil, "uniform", 2, 2, &a, &b); err != nil {
		return nil, err
	}
	low, err := py.FloatAsFloat64(a)
	if err != nil {
		return nil, err
	}
	high, err := py.FloatAsFloat64(b)
	if err != nil {
		return nil, err
	}
	return py.Float(low + (high-low)*state(self).Float64()), nil
}

// below returns a random number from 0 to n-1.
func below(self py.Object, n py.Int) py.Int { return py.Int(state(self).Int63n(int64(n))) }

func randint(self py.Object, args py.Tuple) (py.Object, error) {
	var a, b py.Object
	if err := py.UnpackTuple(args, nil, "randint", 2, 2, &a, &b); err != nil {
		return nil, err
	}
	low, err := py.Index(a)
	if err != nil {
		return nil, err
	}
	high, err := py.Index(b)
	if err != nil {
		return nil, err
	}
	n := high - low + 1
	if high < low || n <= 0 {
		return nil, py.ExceptionNewf(py.ValueError, "empty range for randint(%d, %d)", low, high)
	}
	return low + below(self, n), nil
}

func randrange(self py.Object, args py.Tuple) (py.Object, error) {
	r, err := py.RangeNew(py.RangeType, args, nil)
	if err != nil {
		return nil, err
	}
	n := r.(*py.Range).Length
	if n <= 0 {
		return nil, py.ExceptionNewf(py.ValueError, "empty range for randrange()")
	}
	return py.GetItem(r, below(self, n))
}

func length(seq py.Object) (py.Int, error) {
	n, err := py.Len(seq)
	if err != nil {
		return 0, err
	}
	return py.Index(n)
}

func choice(self py.Object, seq py.Object) (py.Object, error) {
	n, err := length(seq)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, py.ExceptionNewf(py.IndexError, "Cannot choose from an empty sequence")
	}
	return py.GetItem(seq, below(self, n))
}

func choices(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var population, weights, k py.Object
	weights, k = py.None, py.Int(1)
	err := py.ParseTupleAndKeywords(args, kwargs, "O|O$O:choices", []string{"population", "weights", "k"}, &population, &weights, &k)
	if err != nil {
		return nil, err
	}
	count, err := py.Index(k)
	if err != nil {
		return nil, err
	}
	items, err := py.SequenceTuple(population)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, py.ExceptionNewf(py.IndexError, "Cannot choose from an empty population")
	}

	// The total of the weights up to and including each item
	var totals []float64
	total := 0.0
	if weights != py.None {
		list, err := py.SequenceTuple(weights)
		if err != nil {
			return nil, err
		}
		if len(list) != len(items) {
			return nil, py.ExceptionNewf(py.ValueError, "The number of weights does not match the population")
		}
		for _, item := range list {
			weight, err := py.FloatAsFloat64(item)
			if err != nil {
				return nil, err
			}
			total += weight
			totals = append(totals, total)
		}
		if !(total > 0) {
			return nil, py.ExceptionNewf(py.ValueError, "Total of weights must be greater than zero")
		}
	}

	limits := py.ContextLimits(self.(*py.Module).Context)
	out := py.NewList()
	for i := py.Int(0); i < count; i++ {
		if i%1024 == 0 {
			if err := limits.Check(); err != nil {
				return nil, err
			}
			if err := limits.Alloc(1024 * 16); err != nil {
				return nil, err
			}
		}
		at := 0
		if totals == nil {
			at = state(self).Intn(len(items))
		} else {
			for value := state(self).Float64() * total; at < len(items)-1 && value >= totals[at]; {
				at++
			}
		}
		out.Append(items[at])
	}
	return out, nil
}

func shuffle(self py.Object, value py.Object) (py.Object, error) {
	list, ok := value.(*py.List)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "shuffle() needs a list, not '%s'", value.Type().Name)
	}
	state(self).Shuffle(len(list.Items), func(i, j int) {
		list.Items[i], list.Items[j] = list.Items[j], list.Items[i]
	})
	return py.None, nil
}

func sample(self py.Object, args py.Tuple) (py.Object, error) {
	var population, k py.Object
	if err := py.UnpackTuple(args, nil, "sample", 2, 2, &population, &k); err != nil {
		return nil, err
	}
	count, err := py.Index(k)
	if err != nil {
		return nil, err
	}
	switch population.(type) {
	case *py.Set, *py.FrozenSet, py.Mapping:
		return nil, py.ExceptionNewf(py.TypeError, "Population must be a sequence.  For dicts or sets, use sorted(d).")
	}
	sequence, err := py.SequenceTuple(population)
	if err != nil {
		return nil, err
	}
	if count < 0 || int(count) > len(sequence) {
		return nil, py.ExceptionNewf(py.ValueError, "Sample larger than population or is negative")
	}
	items := sequence.Copy()
	state(self).Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
	return py.NewListFromItems(items[:count]), nil
}
