// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Methods of str to change, search and encode text, and to make text of bytes

package py

import (
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// foldings are the letters that casefold() changes in another way than lower().
var foldings = strings.NewReplacer("ß", "ss", "ẞ", "ss", "ς", "σ", "ſ", "s", "ŉ", "ʼn",
	"ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "ﬅ", "st", "ﬆ", "st")

func isIdentifier(s string) bool {
	for i, c := range s {
		if c != '_' && !unicode.IsLetter(c) && (i == 0 || !unicode.IsDigit(c) && !unicode.IsMark(c)) {
			return false
		}
	}
	return s != ""
}

// isTitle reports whether every word starts with an uppercase letter.
func isTitle(s string) bool {
	found, inWord := false, false
	for _, c := range s {
		switch {
		case unicode.IsUpper(c) || unicode.IsTitle(c):
			if inWord {
				return false
			}
			found, inWord = true, true
		case unicode.IsLower(c):
			if !inWord {
				return false
			}
		default:
			inWord = false
		}
	}
	return found
}

// rfind returns the highest index of args[0], in characters, or -1.
func (s String) rfind(name string, args Tuple) (int, error) {
	sub, err := textArg(name, args[0])
	if err != nil {
		return 0, err
	}
	size := s.len()
	bounds := []int{0, size}
	for i, arg := range args[1:] {
		if arg == None {
			continue
		}
		if bounds[i], err = IndexInt(arg); err != nil {
			return 0, err
		}
	}
	start, end := stringSearchBounds(bounds[0], bounds[1], size)
	if start > end {
		return -1, nil
	}
	part := string(s.slice(start, end, size))
	i := strings.LastIndex(part, sub)
	if i < 0 {
		return -1, nil
	}
	return start + String(part[:i]).len(), nil
}

// rsplit splits from the end, at most max times when max is not negative.
func (s String) rsplit(sep Object, max int) (Object, error) {
	var parts []Object
	rest := string(s)
	switch sep := sep.(type) {
	case NoneType:
		rest = strings.TrimRightFunc(rest, unicode.IsSpace)
		for rest != "" {
			i := strings.LastIndexFunc(rest, unicode.IsSpace)
			if i < 0 || max == 0 {
				parts = append(parts, String(strings.TrimRightFunc(rest, unicode.IsSpace)))
				break
			}
			_, width := utf8.DecodeRuneInString(rest[i:])
			parts = append(parts, String(rest[i+width:]))
			rest = strings.TrimRightFunc(rest[:i], unicode.IsSpace)
			max--
		}
	case String:
		if sep == "" {
			return nil, ExceptionNewf(ValueError, "empty separator")
		}
		for ; ; max-- {
			i := strings.LastIndex(rest, string(sep))
			if i < 0 || max == 0 {
				parts = append(parts, String(rest))
				break
			}
			parts = append(parts, String(rest[i+len(sep):]))
			rest = rest[:i]
		}
	default:
		return nil, ExceptionNewf(TypeError, "must be str or None, not %s", sep.Type().Name)
	}
	Tuple(parts).Reverse()
	return NewListFromItems(parts), nil
}

func (s String) expandTabs(size int) (Object, error) {
	var out strings.Builder
	column := 0
	for _, c := range s {
		switch c {
		case '\t':
			if size <= 0 {
				continue
			}
			spaces := size - column%size
			if spaces > maxReprSize-out.Len() {
				return nil, ExceptionNewf(MemoryError, "text is too long")
			}
			out.WriteString(strings.Repeat(" ", spaces))
			column += spaces
			continue
		case '\n', '\r':
			column = -1
		}
		out.WriteRune(c)
		column++
	}
	return String(out.String()), nil
}

// translate replaces every character with what table has for its number.
func (s String) translate(table Object) (Object, error) {
	var out strings.Builder
	seen := map[rune]string{}
	for _, c := range s {
		text, ok := seen[c]
		if !ok {
			value, err := GetItem(table, Int(c))
			switch {
			case err != nil && IsException(LookupError, err):
				text = string(c)
			case err != nil:
				return nil, err
			default:
				switch x := value.(type) {
				case NoneType:
				case String:
					text = string(x)
				case Int:
					if x < 0 || x > unicode.MaxRune {
						return nil, ExceptionNewf(ValueError, "character mapping must be in range(0x110000)")
					}
					text = string(rune(x))
				default:
					return nil, ExceptionNewf(TypeError, "character mapping must return integer, None or str")
				}
			}
			seen[c] = text
		}
		if len(text) > maxReprSize-out.Len() {
			return nil, ExceptionNewf(MemoryError, "text is too long")
		}
		out.WriteString(text)
	}
	return String(out.String()), nil
}

func makeTrans(self Object, args Tuple) (Object, error) {
	if err := checkArgs("maketrans", args, 1, 3); err != nil {
		return nil, err
	}
	out := NewDict()
	if len(args) == 1 {
		table, ok := args[0].(Mapping)
		if !ok {
			return nil, ExceptionNewf(TypeError, "if you give only one argument to maketrans it must be a dict")
		}
		for _, key := range table.Keys() {
			value, _, err := table.Get(key)
			if err != nil {
				return nil, err
			}
			if text, ok := key.(String); ok {
				if text.len() != 1 {
					return nil, ExceptionNewf(ValueError, "string keys in translate table must be of length 1")
				}
				c, _ := utf8.DecodeRuneInString(string(text))
				key = Int(c)
			} else if _, ok := key.(Int); !ok {
				return nil, ExceptionNewf(TypeError, "keys in translate table must be strings or integers")
			}
			if err := out.Set(key, value); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	var texts [3][]rune
	for i, arg := range args {
		text, err := textArg("maketrans()", arg)
		if err != nil {
			return nil, err
		}
		texts[i] = []rune(text)
	}
	if len(texts[0]) != len(texts[1]) {
		return nil, ExceptionNewf(ValueError, "the first two maketrans arguments must have equal length")
	}
	for i, c := range texts[0] {
		if err := out.Set(Int(c), Int(texts[1][i])); err != nil {
			return nil, err
		}
	}
	for _, c := range texts[2] {
		if err := out.Set(Int(c), None); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// encodingArgs reads the encoding and errors arguments of encode() and decode().
// It returns the highest character of the encoding, or -1 for utf-8.
func encodingArgs(name string, args Tuple, kwargs StringDict) (highest rune, encoding, errors string, err error) {
	var encodingObj, errorsObj Object = String("utf-8"), String("strict")
	err = ParseTupleAndKeywords(args, kwargs, "|OO:"+name, []string{"encoding", "errors"}, &encodingObj, &errorsObj)
	if err != nil {
		return 0, "", "", err
	}
	if encoding, err = textArg(name+"()", encodingObj); err != nil {
		return 0, "", "", err
	}
	if errors, err = textArg(name+"()", errorsObj); err != nil {
		return 0, "", "", err
	}
	switch strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(encoding)) {
	case "utf8":
		return -1, "utf-8", errors, nil
	case "ascii", "usascii", "646":
		return unicode.MaxASCII, "ascii", errors, nil
	case "latin1", "iso88591", "l1":
		return unicode.MaxLatin1, "latin-1", errors, nil
	}
	return 0, "", "", ExceptionNewf(LookupError, "unknown encoding: %s", encoding)
}

func (s String) encode(args Tuple, kwargs StringDict) (Object, error) {
	highest, encoding, errors, err := encodingArgs("encode", args, kwargs)
	if err != nil {
		return nil, err
	}
	if highest < 0 {
		return Bytes(s), nil
	}
	out := make(Bytes, 0, len(s))
	i := 0
	for _, c := range s {
		switch {
		case c <= highest:
			out = append(out, byte(c))
		case errors == "ignore":
		case errors == "replace":
			out = append(out, '?')
		case errors == "strict":
			return nil, ExceptionNewf(UnicodeEncodeError, "'%s' codec can't encode character %s in position %d: ordinal not in range(%d)", encoding, StringEscape(String(string(c)), true), i, highest+1)
		default:
			return nil, ExceptionNewf(LookupError, "unknown error handler name '%s'", errors)
		}
		i++
	}
	return out, nil
}

func (b Bytes) decode(args Tuple, kwargs StringDict) (Object, error) {
	highest, encoding, errors, err := encodingArgs("decode", args, kwargs)
	if err != nil {
		return nil, err
	}
	if highest < 0 && utf8.Valid(b) {
		return String(b), nil
	}
	var out strings.Builder
	for i := 0; i < len(b); {
		c, size := rune(b[i]), 1
		valid := c <= highest
		if highest < 0 {
			c, size = utf8.DecodeRune(b[i:])
			valid = c != utf8.RuneError || size > 1
		}
		switch {
		case valid:
			out.WriteRune(c)
		case errors == "ignore":
		case errors == "replace":
			out.WriteRune(utf8.RuneError)
		case errors == "strict":
			return nil, ExceptionNewf(UnicodeDecodeError, "'%s' codec can't decode byte 0x%02x in position %d", encoding, b[i], i)
		default:
			return nil, ExceptionNewf(LookupError, "unknown error handler name '%s'", errors)
		}
		i += size
	}
	return String(out.String()), nil
}

func init() {
	test := func(name, doc string, fn func(s string) bool) {
		stringMethod(name, doc, 0, 0, func(s String, args Tuple) (Object, error) {
			return NewBool(fn(string(s))), nil
		})
	}
	test("isascii", "isascii() -> whether all characters are ASCII", func(s string) bool {
		return strings.IndexFunc(s, func(c rune) bool { return c > unicode.MaxASCII }) < 0
	})
	test("isprintable", "isprintable() -> whether all characters can be printed", func(s string) bool {
		return strings.IndexFunc(s, func(c rune) bool { return !strconv.IsPrint(c) }) < 0
	})
	test("isidentifier", "isidentifier() -> whether the text can be the name of a variable", isIdentifier)
	test("istitle", "istitle() -> whether every word starts with an uppercase letter", isTitle)

	stringMethod("casefold", "casefold() -> the text for a comparison without uppercase and lowercase", 0, 0, func(s String, args Tuple) (Object, error) {
		return String(foldings.Replace(strings.ToLower(string(s)))), nil
	})
	stringMethod("removeprefix", "removeprefix(prefix) -> the text without prefix at the start", 1, 1, func(s String, args Tuple) (Object, error) {
		prefix, err := textArg("removeprefix()", args[0])
		return String(strings.TrimPrefix(string(s), prefix)), err
	})
	stringMethod("removesuffix", "removesuffix(suffix) -> the text without suffix at the end", 1, 1, func(s String, args Tuple) (Object, error) {
		suffix, err := textArg("removesuffix()", args[0])
		return String(strings.TrimSuffix(string(s), suffix)), err
	})
	stringMethod("rfind", "rfind(sub[, start[, end]]) -> the highest index of sub, or -1", 1, 3, func(s String, args Tuple) (Object, error) {
		i, err := s.rfind("rfind()", args)
		return Int(i), err
	})
	stringMethod("rindex", "rindex(sub[, start[, end]]) -> like rfind, with a ValueError when sub is not found", 1, 3, func(s String, args Tuple) (Object, error) {
		i, err := s.rfind("rindex()", args)
		if err == nil && i < 0 {
			return nil, ExceptionNewf(ValueError, "substring not found")
		}
		return Int(i), err
	})
	stringMethod("rpartition", "rpartition(sep) -> (before, sep, after) of the last sep", 1, 1, func(s String, args Tuple) (Object, error) {
		sep, err := textArg("rpartition()", args[0])
		if err != nil {
			return nil, err
		}
		if sep == "" {
			return nil, ExceptionNewf(ValueError, "empty separator")
		}
		i := strings.LastIndex(string(s), sep)
		if i < 0 {
			return Tuple{String(""), String(""), s}, nil
		}
		return Tuple{s[:i], String(sep), s[i+len(sep):]}, nil
	})
	stringMethod("translate", "translate(table) -> the characters replaced by those in table, see maketrans", 1, 1, func(s String, args Tuple) (Object, error) {
		return s.translate(args[0])
	})
	stringMethod("format_map", "format_map(mapping) -> the text with the {} fields replaced", 1, 1, func(s String, args Tuple) (Object, error) {
		values, err := MakeMapping(args[0])
		if err != nil {
			return nil, err
		}
		// Only names can be used in the text, so the other keys do not matter
		names := StringDict{}
		for _, key := range values.Keys() {
			if name, ok := key.(String); ok {
				if names[string(name)], _, err = values.Get(key); err != nil {
					return nil, err
				}
			}
		}
		return FormatString(string(s), nil, names)
	})
	StringType.Dict["maketrans"] = &StaticMethod{Callable: MustNewMethod("maketrans", makeTrans, 0, "maketrans(x[, y[, z]]) -> a table for translate")}

	withKeywords := func(name, doc string, fn func(s String, args Tuple, kwargs StringDict) (Object, error)) {
		StringType.Dict[name] = MustNewMethod(name, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
			s, ok := self.(String)
			if !ok {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'str' object", name)
			}
			return fn(s, args, kwargs)
		}, 0, doc)
	}
	withKeywords("encode", "encode(encoding='utf-8', errors='strict') -> the text as bytes", String.encode)
	withKeywords("rsplit", "rsplit(sep=None, maxsplit=-1) -> a list of the parts, split from the end", func(s String, args Tuple, kwargs StringDict) (Object, error) {
		var sep, max Object = None, Int(-1)
		if err := ParseTupleAndKeywords(args, kwargs, "|OO:rsplit", []string{"sep", "maxsplit"}, &sep, &max); err != nil {
			return nil, err
		}
		n, err := IndexInt(max)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n = math.MaxInt
		}
		return s.rsplit(sep, n)
	})
	withKeywords("expandtabs", "expandtabs(tabsize=8) -> the text with spaces for tabs", func(s String, args Tuple, kwargs StringDict) (Object, error) {
		var size Object = Int(8)
		if err := ParseTupleAndKeywords(args, kwargs, "|O:expandtabs", []string{"tabsize"}, &size); err != nil {
			return nil, err
		}
		n, err := IndexInt(size)
		if err != nil {
			return nil, err
		}
		return s.expandTabs(n)
	})

	BytesType.Dict["decode"] = MustNewMethod("decode", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).decode(args, kwargs)
	}, 0, "decode(encoding='utf-8', errors='strict') -> the bytes as text")
	BytesType.Dict["hex"] = MustNewMethod("hex", func(self Object) (Object, error) {
		return String(hex.EncodeToString(self.(Bytes))), nil
	}, 0, "hex() -> two hexadecimal digits for every byte")
	BytesType.Dict["fromhex"] = &StaticMethod{Callable: MustNewMethod("fromhex", func(self Object, text Object) (Object, error) {
		digits, err := textArg("fromhex()", text)
		if err != nil {
			return nil, err
		}
		out, err := hex.DecodeString(strings.Join(strings.Fields(digits), ""))
		if err != nil {
			return nil, ExceptionNewf(ValueError, "non-hexadecimal number found in fromhex() arg")
		}
		return Bytes(out), nil
	}, 0, "fromhex(text) -> the bytes of hexadecimal digits")}
}
