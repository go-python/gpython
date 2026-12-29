// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// More methods of str, list and tuple

package py

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func stringMethod(name, doc string, min, max int, fn func(s String, args Tuple) (Object, error)) {
	StringType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
		s, ok := self.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'str' object", name)
		}
		if err := checkArgs(name, args, min, max); err != nil {
			return nil, err
		}
		return fn(s, args)
	}, 0, doc)
}

func listMethod(name, doc string, min, max int, fn func(l *List, args Tuple) (Object, error)) {
	ListType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple) (Object, error) {
		l, ok := self.(*List)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'list' object", name)
		}
		if err := checkArgs(name, args, min, max); err != nil {
			return nil, err
		}
		return fn(l, args)
	}, 0, doc)
}

// all reports whether s has characters, and all of them are accepted.
func (s String) all(accept func(rune) bool) (Object, error) {
	for _, c := range s {
		if !accept(c) {
			return False, nil
		}
	}
	return NewBool(s != ""), nil
}

// hasCase reports whether s has letters in the case, and none in the other case.
func (s String) hasCase(want, other func(rune) bool) (Object, error) {
	found := false
	for _, c := range s {
		if other(c) {
			return False, nil
		}
		found = found || want(c)
	}
	return NewBool(found), nil
}

func (s String) title() String {
	var out strings.Builder
	inWord := false
	for _, c := range s {
		if inWord {
			out.WriteRune(unicode.ToLower(c))
		} else {
			out.WriteRune(unicode.ToTitle(c))
		}
		inWord = unicode.IsLetter(c)
	}
	return String(out.String())
}

// adjust adds a fill on the left and right, so that s has the width in args.
func (s String) adjust(args Tuple, sides func(missing, width int) (left int)) (Object, error) {
	width, err := IndexInt(args[0])
	if err != nil {
		return nil, err
	}
	fill := String(" ")
	if len(args) > 1 {
		var ok bool
		if fill, ok = args[1].(String); !ok || fill.len() != 1 {
			return nil, ExceptionNewf(TypeError, "The fill character must be exactly one character long")
		}
	}
	missing := width - s.len()
	if missing <= 0 {
		return s, nil
	}
	left := sides(missing, width)
	return String(strings.Repeat(string(fill), left)) + s + String(strings.Repeat(string(fill), missing-left)), nil
}

func (s String) lines() []Object {
	var lines []Object
	rest := strings.ReplaceAll(strings.ReplaceAll(string(s), "\r\n", "\n"), "\r", "\n")
	for rest != "" {
		end := strings.IndexByte(rest, '\n')
		if end < 0 {
			return append(lines, String(rest))
		}
		lines = append(lines, String(rest[:end]))
		rest = rest[end+1:]
	}
	return lines
}

func textArg(name string, arg Object) (string, error) {
	text, ok := arg.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "%s: must be str, not %s", name, arg.Type().Name)
	}
	return string(text), nil
}

// indexOf returns the first position of a value in items[start:stop], or -1.
func indexOf(items []Object, args Tuple) (int, error) {
	start, stop := 0, len(items)
	for i, bound := range []*int{&start, &stop} {
		if len(args) > i+1 {
			n, err := IndexInt(args[i+1])
			if err != nil {
				return 0, err
			}
			if n < 0 {
				n += len(items)
			}
			if n < 0 {
				n = 0
			}
			if n < *bound || i == 0 {
				*bound = n
			}
		}
	}
	for i := start; i < stop; i++ {
		if equal, err := containerEq(items[i], args[0]); err != nil || equal {
			return i, err
		}
	}
	return -1, nil
}

func countOf(items []Object, value Object) (Object, error) {
	count := 0
	for _, item := range items {
		equal, err := containerEq(item, value)
		if err != nil {
			return nil, err
		}
		if equal {
			count++
		}
	}
	return Int(count), nil
}

func init() {
	StringType.Dict["format"] = MustNewMethod("format", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		s, ok := self.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor 'format' requires a 'str' object")
		}
		return FormatString(string(s), args, kwargs)
	}, 0, "format(*args, **kwargs) -> the text with the {} fields replaced")

	stringMethod("isdigit", "isdigit() -> whether all characters are digits", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(unicode.IsDigit)
	})
	stringMethod("isdecimal", "isdecimal() -> whether all characters are decimal", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(unicode.IsDigit)
	})
	stringMethod("isnumeric", "isnumeric() -> whether all characters are numeric", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(unicode.IsNumber)
	})
	stringMethod("isalpha", "isalpha() -> whether all characters are letters", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(unicode.IsLetter)
	})
	stringMethod("isalnum", "isalnum() -> whether all characters are letters or numbers", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(func(c rune) bool { return unicode.IsLetter(c) || unicode.IsNumber(c) })
	})
	stringMethod("isspace", "isspace() -> whether all characters are white space", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.all(unicode.IsSpace)
	})
	stringMethod("isupper", "isupper() -> whether all letters are uppercase", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.hasCase(unicode.IsUpper, unicode.IsLower)
	})
	stringMethod("islower", "islower() -> whether all letters are lowercase", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.hasCase(unicode.IsLower, unicode.IsUpper)
	})
	stringMethod("title", "title() -> every word starts with an uppercase letter", 0, 0, func(s String, args Tuple) (Object, error) {
		return s.title(), nil
	})
	stringMethod("capitalize", "capitalize() -> only the first character is uppercase", 0, 0, func(s String, args Tuple) (Object, error) {
		first, size := utf8.DecodeRuneInString(string(s))
		if s == "" {
			return s, nil
		}
		return String(string(unicode.ToTitle(first)) + strings.ToLower(string(s[size:]))), nil
	})
	stringMethod("swapcase", "swapcase() -> uppercase becomes lowercase and the other way around", 0, 0, func(s String, args Tuple) (Object, error) {
		return String(strings.Map(func(c rune) rune {
			if unicode.IsUpper(c) {
				return unicode.ToLower(c)
			}
			return unicode.ToUpper(c)
		}, string(s))), nil
	})
	stringMethod("ljust", "ljust(width, fill=' ') -> the text on the left of a field", 1, 2, func(s String, args Tuple) (Object, error) {
		return s.adjust(args, func(missing, width int) int { return 0 })
	})
	stringMethod("rjust", "rjust(width, fill=' ') -> the text on the right of a field", 1, 2, func(s String, args Tuple) (Object, error) {
		return s.adjust(args, func(missing, width int) int { return missing })
	})
	stringMethod("center", "center(width, fill=' ') -> the text in the middle of a field", 1, 2, func(s String, args Tuple) (Object, error) {
		return s.adjust(args, func(missing, width int) int { return missing/2 + (missing & width & 1) })
	})
	stringMethod("zfill", "zfill(width) -> zeros before the text", 1, 1, func(s String, args Tuple) (Object, error) {
		sign := String("")
		if strings.HasPrefix(string(s), "-") || strings.HasPrefix(string(s), "+") {
			sign, s = s[:1], s[1:]
		}
		width, err := IndexInt(args[0])
		if err != nil {
			return nil, err
		}
		res, err := s.adjust(Tuple{Int(width - len(sign)), String("0")}, func(missing, width int) int { return missing })
		if err != nil {
			return nil, err
		}
		return sign + res.(String), nil
	})
	stringMethod("splitlines", "splitlines() -> a list of the lines", 0, 0, func(s String, args Tuple) (Object, error) {
		return NewListFromItems(s.lines()), nil
	})
	stringMethod("index", "index(sub[, start[, end]]) -> like find, with a ValueError when sub is not found", 1, 3, func(s String, args Tuple) (Object, error) {
		res, err := s.find(args)
		if err == nil && res == Int(-1) {
			return nil, ExceptionNewf(ValueError, "substring not found")
		}
		return res, err
	})
	stringMethod("rfind", "rfind(sub) -> the highest index of sub, or -1", 1, 1, func(s String, args Tuple) (Object, error) {
		sub, err := textArg("rfind()", args[0])
		if err != nil {
			return nil, err
		}
		i := strings.LastIndex(string(s), sub)
		if i < 0 {
			return Int(-1), nil
		}
		return Int(s[:i].len()), nil
	})
	stringMethod("partition", "partition(sep) -> (before, sep, after)", 1, 1, func(s String, args Tuple) (Object, error) {
		sep, err := textArg("partition()", args[0])
		if err != nil {
			return nil, err
		}
		if sep == "" {
			return nil, ExceptionNewf(ValueError, "empty separator")
		}
		i := strings.Index(string(s), sep)
		if i < 0 {
			return Tuple{s, String(""), String("")}, nil
		}
		return Tuple{s[:i], String(sep), s[i+len(sep):]}, nil
	})

	listMethod("extend", "extend(iterable) -> add all values", 1, 1, func(l *List, args Tuple) (Object, error) {
		items, err := SequenceTuple(args[0])
		if err != nil {
			return nil, err
		}
		l.Extend(items)
		return None, nil
	})
	listMethod("pop", "pop(index=-1) -> remove and return a value", 0, 1, func(l *List, args Tuple) (Object, error) {
		if len(l.Items) == 0 {
			return nil, ExceptionNewf(IndexError, "pop from empty list")
		}
		i := len(l.Items) - 1
		if len(args) == 1 {
			var err error
			if i, err = IndexInt(args[0]); err != nil {
				return nil, err
			}
			if i < 0 {
				i += len(l.Items)
			}
			if i < 0 || i >= len(l.Items) {
				return nil, ExceptionNewf(IndexError, "pop index out of range")
			}
		}
		value := l.Items[i]
		l.DelItem(i)
		return value, nil
	})
	listMethod("insert", "insert(index, value) -> add a value before index", 2, 2, func(l *List, args Tuple) (Object, error) {
		i, err := IndexInt(args[0])
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += len(l.Items)
		}
		if i < 0 {
			i = 0
		}
		if i > len(l.Items) {
			i = len(l.Items)
		}
		l.Items = append(l.Items, nil)
		copy(l.Items[i+1:], l.Items[i:])
		l.Items[i] = args[1]
		return None, nil
	})
	listMethod("remove", "remove(value) -> remove the first one, a ValueError when there is none", 1, 1, func(l *List, args Tuple) (Object, error) {
		i, err := indexOf(l.Items, args)
		if err != nil {
			return nil, err
		}
		if i < 0 {
			return nil, ExceptionNewf(ValueError, "list.remove(x): x not in list")
		}
		l.DelItem(i)
		return None, nil
	})
	listMethod("index", "index(value[, start[, stop]]) -> the first index of value", 1, 3, func(l *List, args Tuple) (Object, error) {
		i, err := indexOf(l.Items, args)
		if err == nil && i < 0 {
			text, err := ReprAsString(args[0])
			if err != nil {
				return nil, err
			}
			return nil, ExceptionNewf(ValueError, "%s is not in list", text)
		}
		return Int(i), err
	})
	listMethod("count", "count(value) -> how often value is in the list", 1, 1, func(l *List, args Tuple) (Object, error) {
		return countOf(l.Items, args[0])
	})
	listMethod("reverse", "reverse() -> reverse the list", 0, 0, func(l *List, args Tuple) (Object, error) {
		Tuple(l.Items).Reverse()
		return None, nil
	})
	listMethod("clear", "clear() -> remove all values", 0, 0, func(l *List, args Tuple) (Object, error) {
		l.Items = nil
		return None, nil
	})
	listMethod("copy", "copy() -> a new list with the same values", 0, 0, func(l *List, args Tuple) (Object, error) {
		return l.Copy(), nil
	})

	TupleType.Dict["index"] = MustNewMethod("index", func(self Object, args Tuple) (Object, error) {
		if err := checkArgs("index", args, 1, 3); err != nil {
			return nil, err
		}
		i, err := indexOf(self.(Tuple), args)
		if err == nil && i < 0 {
			return nil, ExceptionNewf(ValueError, "tuple.index(x): x not in tuple")
		}
		return Int(i), err
	}, 0, "index(value[, start[, stop]]) -> the first index of value")
	TupleType.Dict["count"] = MustNewMethod("count", func(self Object, value Object) (Object, error) {
		return countOf(self.(Tuple), value)
	}, 0, "count(value) -> how often value is in the tuple")
}
