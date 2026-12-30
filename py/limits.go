// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Limits for running scripts

package py

import (
	"context"
	"math/big"
	"math/bits"
	"strings"
	"time"
	"unicode/utf8"
)

// DefaultMaxDepth is how deep calls can be nested when ContextOpts.MaxDepth is 0.
const DefaultMaxDepth = 1000

const (
	entrySize  = 128     // about the bytes of an item in a dict, or of a small object
	objectSize = 16      // bytes of an item in a list or tuple
	sourceSize = 100     // about the bytes that compiling a character of source takes
	maxIntBits = 1 << 20 // size of an int when memory is limited, or read from a text. A larger one takes seconds to calculate
	maxPowMod  = 1 << 28 // work of pow(a, b, m) when memory is limited, about a third of a second
	checkEvery = 1024    // instructions, or items, between looking at the clock
)

// Limits stops scripts that run too long or use too much memory.
//
// The errors of the Go context and of the memory limit are not Python exceptions,
// so a script can not catch them. Once they have occurred, all code in the
// context stops. A nil *Limits has no limits.
type Limits struct {
	ctx      context.Context
	done     <-chan struct{}
	deadline time.Time // zero when there is none
	ticks    int
	maxDepth int
	depth    int
	maxAlloc int64
	alloc    int64
	err      error
}

// MemoryLimitError is returned when a script has used more than ContextOpts.MaxAlloc.
type MemoryLimitError struct {
	Limit int64
}

func (e *MemoryLimitError) Error() string { return "script uses too much memory" }

// Limiter is implemented by a Context that limits the code it runs.
type Limiter interface {
	Limits() *Limits
}

// NewLimits returns the limits of the options.
func NewLimits(opts ContextOpts) *Limits {
	l := &Limits{ctx: opts.GoContext, maxDepth: opts.MaxDepth, maxAlloc: opts.MaxAlloc}
	if l.maxDepth <= 0 {
		l.maxDepth = DefaultMaxDepth
	}
	if l.ctx != nil {
		l.done = l.ctx.Done()
		l.deadline, _ = l.ctx.Deadline()
	}
	return l
}

// ContextLimits returns the limits of ctx, or nil when it has none.
func ContextLimits(ctx Context) *Limits {
	if limiter, ok := ctx.(Limiter); ok {
		return limiter.Limits()
	}
	return nil
}

// Err returns the error that stopped the script, or nil.
func (l *Limits) Err() error {
	if l == nil {
		return nil
	}
	return l.err
}

// Check returns an error when the script has to stop. It is called for every instruction.
func (l *Limits) Check() error {
	if l == nil {
		return nil
	}
	if l.err != nil {
		return l.err
	}
	if l.done == nil {
		return nil
	}
	select {
	case <-l.done:
		l.err = l.ctx.Err()
	default:
		// In WebAssembly timers do not fire while a script runs, so look at the clock as well.
		l.ticks++
		if l.ticks%checkEvery == 0 && !l.deadline.IsZero() && time.Now().After(l.deadline) {
			l.err = context.DeadlineExceeded
		}
	}
	return l.err
}

// Sleep waits, or returns an error as soon as the script has to stop.
func (l *Limits) Sleep(d time.Duration) error {
	if l == nil || l.done == nil {
		time.Sleep(d)
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-l.done:
	}
	return l.Check()
}

// Alloc counts memory that is about to be used, and returns an error when that is
// more than the limit. Memory that is no longer used is not subtracted.
func (l *Limits) Alloc(bytes int64) error {
	if l == nil {
		return nil
	}
	if l.err != nil || l.maxAlloc <= 0 || bytes <= 0 {
		return l.err
	}
	if bytes > l.maxAlloc-l.alloc {
		l.err = &MemoryLimitError{Limit: l.maxAlloc}
		return l.err
	}
	l.alloc += bytes
	return nil
}

// Enter counts a call, and returns a RecursionError when calls are nested too
// deep. Every Enter without an error needs a Leave.
func (l *Limits) Enter() error {
	if l == nil {
		return nil
	}
	if l.depth >= l.maxDepth {
		return ExceptionNewf(RecursionError, "maximum recursion depth exceeded")
	}
	l.depth++
	return nil
}

// Leave ends a call that was counted with Enter.
func (l *Limits) Leave() {
	if l != nil {
		l.depth--
	}
}

func (l *Limits) limitsMemory() bool { return l != nil && l.maxAlloc > 0 }

// allocTimes counts size*count bytes, without overflowing.
func (l *Limits) allocTimes(size, count int64) error {
	if size <= 0 || count <= 0 {
		return nil
	}
	if count > l.maxAlloc/size {
		return l.Alloc(l.maxAlloc + 1)
	}
	return l.Alloc(size * count)
}

// sizeOf returns about how many bytes the content of a value takes.
func sizeOf(v Object) int64 {
	switch x := v.(type) {
	case String:
		return int64(len(x))
	case Bytes:
		return int64(len(x))
	case Tuple:
		return int64(len(x)) * objectSize
	case *List:
		return int64(len(x.Items)) * objectSize
	case *BigInt:
		return int64((*big.Int)(x).BitLen() / 8)
	case *Set:
		return int64(x.dict.Len()) * entrySize
	case *FrozenSet:
		return int64(x.dict.Len()) * entrySize
	case Mapping:
		return int64(x.Len()) * entrySize
	case *DictView:
		return int64(x.dict.Len()) * entrySize
	}
	return 0
}

func intBits(v Object) (int64, bool) {
	switch x := v.(type) {
	case Bool:
		return 1, true
	case Int:
		if x < 0 {
			x = -x
		}
		return int64(bits.Len64(uint64(x))), true
	case *BigInt:
		return int64((*big.Int)(x).BitLen()), true
	}
	return 0, false
}

// checkInt limits the size of an int that is calculated.
func (l *Limits) checkInt(bits int64) error {
	if bits > maxIntBits {
		return l.Alloc(l.maxAlloc + 1)
	}
	return l.Alloc(bits / 8)
}

// Int counts the memory of an int of a number of bits, for Go code that is about to
// calculate one. It returns an error when that can take too long to stop in time.
func (l *Limits) Int(bits int64) error {
	if !l.limitsMemory() {
		return nil
	}
	return l.checkInt(bits)
}

// Add counts the memory of a + b, before it is calculated.
func (l *Limits) Add(a, b Object) error {
	if !l.limitsMemory() {
		return nil
	}
	return l.Alloc(sizeOf(a) + sizeOf(b))
}

// InplaceAdd counts the memory of a += b, before it is calculated.
func (l *Limits) InplaceAdd(a, b Object) error {
	if _, ok := a.(*List); ok && l.limitsMemory() {
		return l.Alloc(sizeOf(b))
	}
	return l.Add(a, b)
}

// Mul counts the memory of a * b, before it is calculated.
func (l *Limits) Mul(a, b Object) error {
	if !l.limitsMemory() {
		return nil
	}
	aBits, aInt := intBits(a)
	bBits, bInt := intBits(b)
	switch {
	case aInt && bInt:
		if aBits+bBits < 64 {
			return nil
		}
		return l.checkInt(aBits + bBits)
	case aInt:
		a, b = b, a
	case !bInt:
		return nil
	}
	count, err := Index(b)
	if err != nil {
		return nil // The operation gives the error
	}
	return l.allocTimes(sizeOf(a), int64(count))
}

// Pow counts the memory of a ** b, before it is calculated.
func (l *Limits) Pow(a, b Object) error {
	if !l.limitsMemory() {
		return nil
	}
	aBits, ok := intBits(a)
	if !ok || aBits <= 1 {
		return nil
	}
	if _, ok := intBits(b); !ok {
		return nil
	}
	exponent, err := Index(b)
	if err != nil {
		if negative, _ := Lt(b, Int(0)); negative == True {
			return nil
		}
		return l.Alloc(l.maxAlloc + 1)
	}
	if exponent <= 0 {
		return nil
	}
	if int64(exponent) > maxIntBits {
		return l.checkInt(maxIntBits + 1)
	}
	return l.checkInt(aBits * int64(exponent))
}

// powMod limits the time of pow(a, b, m), which needs little memory.
func (l *Limits) powMod(b, m Object) error {
	if !l.limitsMemory() {
		return nil
	}
	bBits, bInt := intBits(b)
	mBits, mInt := intBits(m)
	if !bInt || !mInt {
		return nil // The operation gives the error
	}
	words := mBits/64 + 1
	if words > maxPowMod/words || bBits > maxPowMod/(words*words) {
		return l.Alloc(l.maxAlloc + 1)
	}
	return nil
}

// Lshift counts the memory of a << b, before it is calculated.
func (l *Limits) Lshift(a, b Object) error {
	if !l.limitsMemory() {
		return nil
	}
	bits, ok := intBits(a)
	if !ok || bits == 0 {
		return nil
	}
	shift, err := Index(b)
	if err != nil {
		return nil // The operation gives the error
	}
	if int64(shift) > maxIntBits {
		return l.checkInt(maxIntBits + 1)
	}
	if shift < 0 || bits+int64(shift) < 64 {
		return nil
	}
	return l.checkInt(bits + int64(shift))
}

// Call counts the memory of the calls to methods and types that can make a large
// value of small ones, before they are called.
func (l *Limits) Call(fn Object, args Tuple, kwargs StringDict) error {
	if !l.limitsMemory() {
		return nil
	}
	if key := kwargs["key"]; key != nil {
		// sort and max call the key themselves, without counting
		switch f := key.(type) {
		case *Method:
			if f.self != nil {
				return ExceptionNewf(TypeError, "%s can not be used as a key", f.Name)
			}
		case *BoundMethod:
			if method, ok := f.Method.(*Method); ok {
				switch method.Name {
				case "ljust", "rjust", "center", "zfill":
					return ExceptionNewf(TypeError, "%s can not be used as a key", method.Name)
				}
			}
		}
	}
	switch f := fn.(type) {
	case *BoundMethod:
		if method, ok := f.Method.(*Method); ok {
			args = sizeArgument(method.Name, args, kwargs)
			return l.callMethod(f.Self, method.Name, args)
		}
	case *Type:
		if err := l.Alloc(entrySize); err != nil || len(args) != 1 {
			return err
		}
		if n, ok := args[0].(Int); ok && f == BytesType {
			return l.Alloc(int64(n))
		}
		switch f {
		case ListType, TupleType:
			return l.Alloc(sizeOf(args[0]))
		case DictType, SetType, FrozenSetType:
			size := sizeOf(args[0])
			switch args[0].(type) {
			case *List, Tuple:
				size *= entrySize / objectSize
			}
			return l.Alloc(size)
		}
	case *Method:
		if f.self != nil {
			return l.callMethod(f.self, f.Name, args)
		}
		switch f.Name {
		case "eval", "exec", "compile":
			source := kwargs["source"]
			if len(args) > 0 {
				source = args[0]
			}
			return l.allocTimes(sourceSize, sizeOf(source))
		}
		if len(args) == 0 {
			return nil
		}
		if f.unbound {
			args = append(args[:1:1], sizeArgument(f.Name, args[1:], kwargs)...)
			return l.callMethod(args[0], f.Name, args[1:])
		}
		switch f.Name {
		case "pow":
			switch {
			case len(args) == 2 || len(args) == 3 && args[2] == None:
				return l.Pow(args[0], args[1])
			case len(args) == 3:
				return l.powMod(args[1], args[2])
			}
		case "sorted":
			return l.Alloc(sizeOf(args[0]))
		case "sum":
			if len(args) == 2 {
				// Adding lists or strings copies them every time.
				if items, ok := args[0].(*List); ok {
					var total int64
					for _, item := range items.Items {
						total += sizeOf(item)
					}
					return l.allocTimes(total, int64(len(items.Items)))
				}
			}
		}
	}
	return nil
}

// sizeArgument adds the argument for the size of the result when it is given by name.
func sizeArgument(method string, args Tuple, kwargs StringDict) Tuple {
	name := map[string]string{"expandtabs": "tabsize", "to_bytes": "length", "from_bytes": "bytes"}[method]
	if name == "" || len(args) > 0 || kwargs[name] == nil {
		return args
	}
	return Tuple{kwargs[name]}
}

func (l *Limits) callMethod(self Object, name string, args Tuple) error {
	if len(args) == 1 {
		switch name {
		case "__add__", "__iadd__":
			return l.Add(self, args[0])
		case "__radd__":
			return l.Add(args[0], self)
		case "__mul__", "__imul__", "__rmul__":
			return l.Mul(self, args[0])
		case "__pow__", "__ipow__":
			return l.Pow(self, args[0])
		case "__rpow__":
			return l.Pow(args[0], self)
		case "__lshift__", "__ilshift__":
			return l.Lshift(self, args[0])
		case "__rlshift__":
			return l.Lshift(args[0], self)
		}
	}
	if (name == "__pow__" || name == "__ipow__") && len(args) == 2 {
		if args[1] == None {
			return l.Pow(self, args[0])
		}
		return l.powMod(args[0], args[1])
	}
	switch self := self.(type) {
	case String:
		return l.callString(self, name, args)
	case Bytes:
		switch name {
		case "replace":
			return l.replace(string(self), args)
		case "decode", "hex":
			return l.allocTimes(3, int64(len(self)))
		}
	case Int, Bool, *BigInt:
		if name == "to_bytes" && len(args) > 0 {
			if length, ok := args[0].(Int); ok {
				return l.Alloc(int64(length))
			}
		}
	case *Type:
		// from_bytes and fromkeys are methods of a class
		if len(args) > 0 {
			switch name {
			case "from_bytes":
				return l.checkInt(8 * sizeOf(args[0]))
			case "fromkeys":
				return l.Alloc(sizeOf(args[0]) / objectSize * entrySize)
			}
		}
	case *List:
		switch name {
		case "extend":
			if len(args) == 1 {
				return l.Alloc(sizeOf(args[0]))
			}
		case "copy":
			return l.Alloc(sizeOf(self))
		case "append", "insert":
			return l.Alloc(2 * objectSize)
		}
	case *Set, *FrozenSet:
		switch name {
		case "add":
			return l.Alloc(entrySize)
		case "copy", "union", "symmetric_difference", "difference", "intersection":
			if err := l.Alloc(sizeOf(self)); err != nil {
				return err
			}
			return l.allocItems(args)
		case "update", "symmetric_difference_update":
			return l.allocItems(args)
		}
	case Mapping:
		switch name {
		case "setdefault":
			return l.Alloc(entrySize)
		case "copy":
			return l.Alloc(sizeOf(self))
		case "update":
			return l.allocItems(args)
		}
	}
	return nil
}

// allocItems counts the items of values that are added to a dict or set.
func (l *Limits) allocItems(values []Object) error {
	for _, value := range values {
		size := sizeOf(value)
		switch value.(type) {
		case *List, Tuple:
			size *= entrySize / objectSize
		}
		if err := l.Alloc(size); err != nil {
			return err
		}
	}
	return nil
}

// Combine counts the memory of the operators of dicts and sets, such as a | b, before
// they are calculated. For a |= b only the items of b are added.
func (l *Limits) Combine(a, b Object, inplace bool) error {
	if !l.limitsMemory() {
		return nil
	}
	switch a.(type) {
	case *Set, Mapping:
		if inplace {
			return l.allocItems(Tuple{b})
		}
	case *FrozenSet, *DictView:
	default:
		return nil
	}
	return l.allocItems(Tuple{a, b})
}

func (l *Limits) callString(self String, name string, args Tuple) error {
	switch name {
	case "join":
		if len(args) != 1 {
			return nil
		}
		var items []Object
		switch x := args[0].(type) {
		case *List:
			items = x.Items
		case Tuple:
			items = x
		}
		size := int64(len(self))
		if size > 0 {
			if err := l.allocTimes(size, int64(len(items))); err != nil {
				return err
			}
		}
		for _, item := range items {
			if err := l.Alloc(sizeOf(item)); err != nil {
				return err
			}
		}
	case "replace":
		return l.replace(string(self), args)
	case "ljust", "rjust", "center", "zfill":
		if len(args) > 0 {
			if width, ok := args[0].(Int); ok {
				return l.allocTimes(4, int64(width))
			}
		}
	case "expandtabs":
		size := int64(8)
		if len(args) > 0 {
			if n, ok := args[0].(Int); ok {
				size = int64(n)
			}
		}
		if err := l.allocTimes(size, int64(strings.Count(string(self), "\t"))); err != nil {
			return err
		}
		return l.Alloc(int64(len(self)))
	case "translate":
		size := int64(utf8.UTFMax)
		if len(args) > 0 {
			if table, ok := args[0].(*Dict); ok {
				for _, entry := range table.entries {
					if n := sizeOf(entry.value); n > size {
						size = n
					}
				}
			}
		}
		return l.allocTimes(size, int64(len(self)))
	case "split", "rsplit", "splitlines":
		return l.allocTimes(objectSize, int64(len(self)))
	default:
		return l.Alloc(int64(len(self)))
	}
	return nil
}

func (l *Limits) replace(self string, args Tuple) error {
	if len(args) < 2 {
		return nil
	}
	oldSize, newSize := sizeOf(args[0]), sizeOf(args[1])
	count := int64(len(self)) + 1
	if oldSize > 0 {
		count = int64(len(self)) / oldSize
	}
	if err := l.allocTimes(newSize, count); err != nil {
		return err
	}
	return l.Alloc(int64(len(self)))
}

// NextItem is for Go code that goes through items. It checks once in a while
// whether the script has to stop.
func (l *Limits) NextItem(count *int) error { return l.nextItem(count) }

// Watch makes a range, or an iterator that calls a function, stop when the script has to stop, and count its items.
// Go code such as list() and sum() goes through all items at once.
func (l *Limits) Watch(v Object) {
	if l == nil {
		return
	}
	switch x := v.(type) {
	case *Range:
		x.limits = l
	case *Map:
		x.limits = l
	case *Filter:
		x.limits = l
	case *CallIterator:
		x.limits = l
	}
}

// Result counts the memory of a new dict or set that is made of an iterator, such as
// set(range(9)). How large it is, is not known before the call.
func (l *Limits) Result(fn Object, args Tuple, res Object) error {
	if !l.limitsMemory() || len(args) == 0 || sizeOf(args[0]) > 0 {
		return nil
	}
	switch f := fn.(type) {
	case *Type:
		if f != DictType && f != SetType && f != FrozenSetType {
			return nil
		}
	case *BoundMethod:
		if method, ok := f.Method.(*Method); !ok || method.Name != "fromkeys" {
			return nil
		}
	case *Method:
		if f.Name != "fromkeys" {
			return nil
		}
	default:
		return nil
	}
	return l.Alloc(sizeOf(res))
}

// Build counts the memory of a new container with count items.
func (l *Limits) Build(count int) error {
	return l.Alloc(int64(count+2) * objectSize)
}

// Entry counts the memory of an item that is added to a dict or set.
func (l *Limits) Entry() error { return l.Alloc(entrySize) }

// Unwatch is for an iterator that is used by a loop in the script, which is
// checked by itself.
func (l *Limits) Unwatch(v Object) {
	if r, ok := v.(*RangeIterator); ok {
		r.limits = nil
	}
}

func (l *Limits) nextItem(count *int) error {
	if l == nil {
		return nil
	}
	*count++
	if *count%checkEvery != 0 {
		return nil
	}
	l.ticks += checkEvery - 1 - l.ticks%checkEvery
	if err := l.Check(); err != nil {
		return err
	}
	return l.Alloc(checkEvery * objectSize)
}
