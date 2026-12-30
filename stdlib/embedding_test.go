// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdlib_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donseba/gpython/py"
	"github.com/donseba/gpython/pytest"
	_ "github.com/donseba/gpython/stdlib"
)

// The golden files are the output of CPython 3.12, so do not use -regen here.
func TestLikeCPython(t *testing.T) {
	files, err := filepath.Glob("testdata/python/*.py")
	if err != nil || len(files) == 0 {
		t.Fatal("no scripts", err)
	}
	for _, file := range files {
		pytest.RunScript(t, file)
	}
}

// run runs source with a time limit, so that a test never hangs.
func run(t testing.TB, source string, opts py.ContextOpts) (string, error) {
	t.Helper()
	if opts.GoContext == nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		opts.GoContext = ctx
	}
	var out bytes.Buffer
	opts.Stdout, opts.Stderr = &out, &out
	ctx := py.NewContext(opts)
	defer ctx.Close()
	code, err := py.Compile(source+"\n", "<test>", py.ExecMode, 0, true)
	if err != nil {
		return "", err
	}
	_, err = py.RunCode(ctx, code, "<test>", nil)
	return out.String(), err
}

func TestDeadline(t *testing.T) {
	for name, source := range map[string]string{
		"loop":         "while True: pass",
		"except":       "while True:\n  try:\n    while True: pass\n  except: pass",
		"finally":      "def f():\n  try:\n    while True: pass\n  finally:\n    while True: pass\nf()",
		"function":     "def f():\n  while True: pass\nf()",
		"generator":    "def f():\n  while True: yield 1\nfor x in f(): pass",
		"list":         "list(iter(int, 1))",
		"sum of range": "sum(range(10**15))",
		"in range":     "-1.5 in range(10**15)",
		"method":       "class A:\n  def __eq__(s, o):\n    while True: pass\nA() == 1",
		"in str":       "class A:\n  def __str__(s):\n    while True: pass\nprint(A())",
		"exec":         "exec('while True: pass')",
		"hash":         "class A:\n  def __hash__(s):\n    while True: pass\n{A(): 1}",
		"descriptor":   "class D:\n  def __get__(s, o, t):\n    while True: pass\nclass A: x = D()\nA().x",
		"close":        "def f():\n  try: yield 1\n  finally:\n    while True: pass\nx = f()\nnext(x)\nx.close()",
		"translate":    "class T:\n  def __getitem__(s, i):\n    while True: pass\n'a'.translate(T())",
		"set update":   "s = set()\ns.update(iter(int, 1))",
		"sumprod":      "import math\nmath.sumprod(iter(int, 1), iter(int, 1))",
	} {
		source := source
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			start := time.Now()
			_, err := run(t, source, py.ContextOpts{GoContext: ctx, MaxAlloc: 1 << 28})
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("got error %v", err)
			}
			if d := time.Since(start); d > 5*time.Second {
				t.Errorf("stopped after %s", d)
			}
		})
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	if _, err := run(t, "while True: pass", py.ContextOpts{GoContext: ctx}); !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v", err)
	}
}

func TestMemory(t *testing.T) {
	for name, source := range map[string]string{
		"string doubling": "s = 'a'\nwhile True: s += s",
		"list doubling":   "l = [1]\nwhile True: l = l + l",
		"extend":          "l = [1]\nwhile True: l.extend(l)",
		"repeat":          "'a' * 10**12",
		"repeat list":     "[0] * 10**10",
		"bytes":           "bytes(10**12)",
		"power":           "3 ** 10**9",
		"pow":             "pow(3, 10**9)",
		"shift":           "1 << 10**10",
		"replace":         "('a' * 10**6).replace('a', 'b' * 10**6)",
		"unbound":         "str.replace('a' * 10**6, 'a', 'b' * 10**6)",
		"join":            "('a' * 10**6).join(['a'] * 10**6)",
		"ljust":           "'a'.ljust(10**12)",
		"dunder":          "'a'.__mul__(10**12)",
		"dunder power":    "(3).__pow__(10**9)",
		"map":             "list(map(('a' * 10**6).__mul__, [10**6]))",
		"append":          "l = []\nwhile True: l.append(1)",
		"dict":            "d = {}\ni = 0\nwhile True:\n  i += 1\n  d[i] = i",
		"comprehension":   "[i for i in range(10**12)]",
		"list of range":   "list(range(10**12))",
		"set":             "set(range(10**12))",
		"objects":         "class A: pass\nl = [A() for i in range(10**12)]",
		"unpack":          "[*range(10**12)]",
		"unpack call":     "print(*range(10**12), *range(10**12))",
		"unpack dict":     "d = {i: i for i in range(1000)}\na = []\nwhile True: a.append({**d})",
		"dict or":         "d = {i: i for i in range(1000)}\na = []\nwhile True: a.append(d | d)",
		"set or":          "d = {i for i in range(1000)}\na = []\nwhile True: a.append(d | d)",
		"fromkeys":        "a = []\nwhile True: a.append(dict.fromkeys(range(1000)))",
		"dir":             "class A:\n  def __dir__(s): return range(10**12)\ndir(A())",
		"to_bytes":        "(1).to_bytes(10**12, 'big')",
		"to_bytes name":   "(1).to_bytes(length=10**12)",
		"expandtabs":      "('\\t' * 10**5).expandtabs(10**6)",
		"translate":       "('a' * 10**5).translate({97: 'b' * 10**5})",
		"comb":            "import math\nmath.comb(10**9, 10**8)",
		"perm":            "import math\nmath.perm(10**9, 10**8)",
		"prod":            "import math\nmath.prod(range(1, 10**9))",
		"lcm":             "import math\nmath.lcm(*range(1, 10**5))",
		"except":          "try: 'a' * 10**12\nexcept: pass\nprint('no')",
	} {
		source := source
		t.Run(name, func(t *testing.T) {
			maxAlloc := int64(32 << 20)
			switch name {
			case "append", "dict", "comprehension", "list of range", "set", "objects", "unpack", "unpack call", "dir":
				maxAlloc = 4 << 20 // These grow by one at a time, which is slow with -race
			}
			out, err := run(t, source, py.ContextOpts{MaxAlloc: maxAlloc})
			var limit *py.MemoryLimitError
			if !errors.As(err, &limit) {
				t.Errorf("got error %v", err)
			}
			if out != "" {
				t.Errorf("got output %q", out)
			}
		})
	}
}

// A calculation with large numbers can not be stopped halfway, so it is refused.
func TestLargeNumbers(t *testing.T) {
	memory := "script uses too much memory"
	for source, want := range map[string]string{
		"import math\nmath.factorial(10**7)":                                            memory,
		"import math\nmath.factorial(2**62)":                                            memory,
		"import math\nlist(map(math.factorial, [10**7]))":                               memory,
		"import math\nsorted([10**7, 10**7], key=math.factorial)":                       memory,
		"pow(7, 7**300000, 7**300001)":                                                  memory,
		"(7).__pow__(7**300000, 7**300001)":                                             memory,
		"list(map(pow, [7], [7**300000], [7**300001]))":                                 memory,
		"pow(3, 10**9, None)":                                                           memory,
		"pow(3, 10**9, 0)":                                                              "ValueError",
		"int('9' * 3000000)":                                                            "ValueError",
		"int('-' + 'z' * 3000000, 36)":                                                  "ValueError",
		"sorted(['9' * 3000000] * 2, key=int)":                                          "ValueError",
		"max(['9' * 3000000] * 2, key=int)":                                             "ValueError",
		"eval('9' * 3000000)":                                                           memory,
		"exec('x=1;' * 3000000)":                                                        memory,
		"compile(source='1,' * 3000000, filename='', mode='eval')":                      memory,
		"list(map(eval, ['9' * 3000000]))":                                              memory,
		"exec('x = ' + '9' * 300000)":                                                   "large",
		"exec('x = 1;' * 20000 + 'print(x)')":                                           "1\n",
		"import math\nprint(math.factorial(25), len(str(math.factorial(20000))))":       "15511210043330985984000000 77338\n",
		"m = 2**4096 - 17\nprint(pow(3, m - 2, m) * 3 < m * 3, pow(3, 200, 13))":        "True 9\n",
		"print(pow(2, 3, -5), pow(5, 2, -5), pow(-2, 3, 5), pow(2, 0, 1))":              "-2 0 2 0\n",
		"print(int('9' * 200000) == 10**200000 - 1, int('f' * 100, 16) == 16**100 - 1)": "True True\n",
	} {
		source, want := source, want
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			out, err := run(t, source, py.ContextOpts{MaxAlloc: 64 << 20})
			if got := out + fmt.Sprint(err); !strings.Contains(got, want) || err == nil && out != want {
				t.Errorf("got %.200q, %.200v", out, err)
			}
			if d := time.Since(start); d > 5*time.Second {
				t.Errorf("took %s", d)
			}
		})
	}
}

// The time limit also works in factorial when the memory is not limited.
func TestFactorialDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := run(t, "import math\nmath.factorial(10**6)", py.ContextOpts{GoContext: ctx}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got error %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("stopped after %s", d)
	}
}

func TestIs(t *testing.T) {
	out, err := run(t, `
a, b = (1, [2]), (1, [2])
print(a is a, a is b, a is not a, a is not b, a is None, a is 1)
c, d = bytes([1, 2]), bytes([1, 2])
print(c is c, c is d, c is not d, c is a)
e, f = {}, {}
print(e is e, e is f, [] is [], None is None, True is True, tuple() is ())
def g(*args, **kwargs): return args is args, kwargs is kwargs, kwargs is e
print(g(1, x=2), int is int, len is len, g is g)
`, py.ContextOpts{})
	want := "True False False True False False\nTrue False True False\nTrue False False True True True\n(True, True, False) True True True\n"
	if err != nil || out != want {
		t.Errorf("got %q, %v", out, err)
	}
}

// These would exhaust the stack of Go, which ends the whole program.
func TestRecursion(t *testing.T) {
	for name, source := range map[string]string{
		"function":  "def f(): f()\nf()",
		"init":      "class A:\n  def __init__(s): A()\nA()",
		"repr":      "class A:\n  def __repr__(s): return repr(s)\nrepr(A())",
		"getattr":   "class A:\n  def __getattr__(s, n): return s.x\nA().x",
		"deep list": "l = []\nfor i in range(100000): l = [l]\nrepr(l)",
		"compare":   "a = []\nb = []\nfor i in range(100000):\n  a = [a]\n  b = [b]\na == b",
		"wide":      "a = [1]\nb = [1]\nfor i in range(60):\n  a = [a, a]\n  b = [b, b]\na == b",
		"cycles":    "a = []\na.append(a)\nb = []\nb.append(b)\na == b",
		"tuple key": "t = ()\nfor i in range(100000): t = (t,)\n{t: 1}",
		"map":       "m = [1]\nfor i in range(100000): m = map(int, m)\nlist(m)",
		"brackets":  "eval('(' * 100000 + '1' + ')' * 100000)\neval('-' * 100000 + '1')",
		"plus":      "eval('1' + '+1' * 100000)",
	} {
		source := source
		t.Run(name, func(t *testing.T) {
			_, err := run(t, source, py.ContextOpts{})
			if err == nil || !strings.Contains(err.Error(), "RecursionError") {
				t.Errorf("got error %v", err)
			}
		})
	}

	out, err := run(t, "def f(): f()\ntry: f()\nexcept RecursionError as e: print(e)\ndef g(n): return n and g(n - 1)\nprint(g(900))", py.ContextOpts{})
	if err != nil || out != "maximum recursion depth exceeded\n0\n" {
		t.Errorf("got %q, %v", out, err)
	}
	if _, err := run(t, "def g(n): return n and g(n - 1)\ng(30)", py.ContextOpts{MaxDepth: 20}); err == nil {
		t.Error("MaxDepth is not used")
	}
}

func TestRestricted(t *testing.T) {
	for source, want := range map[string]string{
		"open('go.mod')":                     "NameError",
		"input()":                            "NameError",
		"import os":                          "ImportError",
		"import sys":                         "ImportError",
		"import tempfile":                    "ImportError",
		"import glob":                        "ImportError",
		"from os import path":                "ImportError",
		"import stdlib_test":                 "ImportError",
		"__import__('os')":                   "ImportError",
		"exec('import os')":                  "ImportError",
		"eval('__import__(\"os\")')":         "ImportError",
		"import math\nmath.os":               "AttributeError",
		"import builtins\nbuiltins.open":     "Error",
		"list.append = 1":                    "TypeError",
		"setattr(str, 'upper', 1)":           "TypeError",
		"del dict.get":                       "TypeError",
		"ValueError.x = 1":                   "TypeError",
		"str.lower(5)":                       "TypeError",
		"str.lower()":                        "TypeError",
		"class A(list): pass\nA().append(1)": "Error",
		"class A(str): pass\nA('a').upper()": "Error",
		"[1].sort(key='a'.__mul__)":          "TypeError",
	} {
		_, err := run(t, source, py.ContextOpts{MaxAlloc: 1 << 20, Restricted: true, Modules: []string{"math", "random"}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v", source, err)
		}
	}
	out, err := run(t, "import math, random\nprint(math.sqrt(16), random.randint(2, 2), f'{1:03}')", py.ContextOpts{Restricted: true, Modules: []string{"math", "random"}})
	if err != nil || out != "4.0 2 001\n" {
		t.Errorf("got %q, %v", out, err)
	}
}

// Go functions can be given to a script as variables.
func TestGoFunction(t *testing.T) {
	var out bytes.Buffer
	ctx := py.NewContext(py.ContextOpts{Restricted: true, Stdout: &out})
	defer ctx.Close()
	var blocks []string
	globals := py.StringDict{
		"blok": py.MustNewMethod("blok", func(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
			var name, hard py.Object
			hard = py.Int(50)
			if err := py.ParseTupleAndKeywords(args, kwargs, "U|i:blok", []string{"naam", "hard"}, &name, &hard); err != nil {
				return nil, err
			}
			blocks = append(blocks, fmt.Sprintf("%s=%d", name, hard))
			return py.Int(len(blocks)), nil
		}, 0, "blok(naam, hard=50)"),
	}
	module, err := ctx.ModuleInit(&py.ModuleImpl{Info: py.ModuleInfo{Name: "script"}, Globals: globals})
	if err != nil {
		t.Fatal(err)
	}
	code, err := py.Compile("print(blok('steen', hard=80))\nprint(blok('gras'))\n", "script", py.ExecMode, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(blocks, out.String()); got != "[steen=80 gras=50]1\n2\n" {
		t.Errorf("got %q", got)
	}
}

func TestSyntaxErrors(t *testing.T) {
	for _, source := range []string{
		"f'{'", "f'}'", "f'{}'", "f'{a!x}'", "f'{a b}'", "f'{a:{b:{c}}}'", "f'{1' '}'", "f'a' b'b'", "f'{#}'",
		"*a", "x = *a", "*a, *b = c", "[*x for x in y]", "{**a, *b}", "f(**a, *b)", "f(a=1, b)", "{1: 2, *a}",
		"x := 1", "x = y := 1", "(x.y := 1)", "[x := 1 for x in y]", "class A: [x := 1 for y in z]", "f(a=x := 1)",
		"x, y: int", "[x]: int = 1", "1: int", "x: int += 1",
		"1_", "1__0", "0x_f_", "1_.5", "1e_5",
		"def f(a=1, b): pass", "lambda a=1, b: 0",
	} {
		if _, err := run(t, source, py.ContextOpts{}); err == nil || !strings.Contains(err.Error(), "SyntaxError") {
			t.Errorf("%s: got error %v", source, err)
		}
	}
}

func TestConcurrent(t *testing.T) {
	var wait sync.WaitGroup
	for i := 0; i < 8; i++ {
		i := i
		wait.Add(1)
		go func() {
			defer wait.Done()
			source := fmt.Sprintf(`
import random
random.seed(%d)
class A:
    n = %d
d = {i: f"{i:>3}" for i in range(200)}
s = {A.n} | {1}
print(A.n, len(d), sorted([3, 1]), random.randint(%d, %d))`, i, i, i, i)
			out, err := run(t, source, py.ContextOpts{Restricted: true, Modules: []string{"random"}, MaxAlloc: 1 << 24})
			if want := fmt.Sprintf("%d 200 [1, 3] %d\n", i, i); err != nil || out != want {
				t.Errorf("got %q, %v", out, err)
			}
		}()
	}
	wait.Wait()
}

func BenchmarkLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := run(b, "x = 0\nfor i in range(100000): x += i", py.ContextOpts{MaxAlloc: 1 << 26}); err != nil {
			b.Fatal(err)
		}
	}
}
