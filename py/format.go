// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Formatting: format(), str.format() and f-strings

package py

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxFormatWidth limits the width and precision. A larger one is a mistake, and
// would use a lot of memory.
const maxFormatWidth = 100000

// formatSpec is a format specification: [[fill]align][sign][#][0][width][grouping][.precision][type]
type formatSpec struct {
	fill      rune
	align     byte // one of <>=^, or 0
	sign      byte // one of + - and space, or 0
	alternate bool
	width     int
	grouping  byte // one of , and _, or 0
	precision int  // -1 when there is none
	kind      byte // the type, or 0
}

func isAlign(r rune) bool { return r == '<' || r == '>' || r == '=' || r == '^' }

func parseFormatSpec(text string) (*formatSpec, error) {
	s := &formatSpec{fill: ' ', precision: -1}
	first, size := utf8.DecodeRuneInString(text)
	if second, _ := utf8.DecodeRuneInString(text[size:]); size < len(text) && isAlign(second) {
		s.fill, s.align = first, byte(second)
		text = text[size+1:]
	} else if isAlign(first) {
		s.align = byte(first)
		text = text[1:]
	}
	take := func(chars string) byte {
		if text != "" && strings.IndexByte(chars, text[0]) >= 0 {
			c := text[0]
			text = text[1:]
			return c
		}
		return 0
	}
	number := func() (int, bool, error) {
		n := 0
		for n < len(text) && text[n] >= '0' && text[n] <= '9' {
			n++
		}
		if n == 0 {
			return 0, false, nil
		}
		value, err := strconv.Atoi(text[:n])
		text = text[n:]
		if err != nil || value > maxFormatWidth {
			return 0, false, ExceptionNewf(ValueError, "Too many decimal digits in format string")
		}
		return value, true, nil
	}

	s.sign = take("+- ")
	s.alternate = take("#") != 0
	if take("0") != 0 && s.align == 0 {
		s.fill, s.align = '0', '='
	}
	var err error
	if s.width, _, err = number(); err != nil {
		return nil, err
	}
	s.grouping = take(",_")
	if take(".") != 0 {
		var ok bool
		if s.precision, ok, err = number(); err != nil {
			return nil, err
		} else if !ok {
			return nil, ExceptionNewf(ValueError, "Format specifier missing precision")
		}
	}
	if len(text) > 1 {
		return nil, ExceptionNewf(ValueError, "Invalid format specifier")
	}
	if text != "" {
		s.kind = text[0]
	}
	return s, nil
}

func (s *formatSpec) unknown(v Object) error {
	return ExceptionNewf(ValueError, "Unknown format code '%c' for object of type '%s'", s.kind, v.Type().Name)
}

// pad adds the fill. The sign and prefix of a number come before it when the align is =.
func (s *formatSpec) pad(prefix, text string, align byte) String {
	if s.align != 0 {
		align = s.align
	}
	missing := s.width - utf8.RuneCountInString(prefix) - utf8.RuneCountInString(text)
	if missing <= 0 {
		return String(prefix + text)
	}
	fill := func(n int) string { return strings.Repeat(string(s.fill), n) }
	switch align {
	case '<':
		return String(prefix + text + fill(missing))
	case '^':
		return String(fill(missing/2) + prefix + text + fill(missing-missing/2))
	case '=':
		return String(prefix + fill(missing) + text)
	}
	return String(fill(missing) + prefix + text)
}

func (s *formatSpec) signOf(negative bool) string {
	switch {
	case negative:
		return "-"
	case s.sign == '+' || s.sign == ' ':
		return string(rune(s.sign))
	}
	return ""
}

// group puts the grouping between the digits. With a 0 before the width, the zeros are grouped as well.
func (s *formatSpec) group(digits string, every, others int) string {
	if s.grouping == 0 {
		return digits
	}
	if s.fill == '0' && s.align == '=' {
		for len(digits)+(len(digits)-1)/every+others < s.width {
			digits = "0" + digits
		}
	}
	var out strings.Builder
	for i := 0; i < len(digits); i++ {
		if i != 0 && (len(digits)-i)%every == 0 {
			out.WriteByte(s.grouping)
		}
		out.WriteByte(digits[i])
	}
	return out.String()
}

func (s *formatSpec) formatInt(v Object, i *big.Int) (Object, error) {
	base, prefix, every := 10, "", 3
	switch s.kind {
	case 0, 'd', 'n':
	case 'b':
		base, prefix, every = 2, "0b", 4
	case 'o':
		base, prefix, every = 8, "0o", 4
	case 'x', 'X':
		base, prefix, every = 16, "0"+string(rune(s.kind)), 4
	case 'c':
		if !i.IsInt64() || i.Int64() < 0 || i.Int64() > utf8.MaxRune {
			return nil, ExceptionNewf(OverflowError, "%%c arg not in range(0x110000)")
		}
		return s.pad("", string(rune(i.Int64())), '<'), nil
	case 'e', 'E', 'f', 'F', 'g', 'G', '%':
		f, _ := new(big.Float).SetInt(i).Float64()
		return s.formatFloat(v, f)
	default:
		return nil, s.unknown(v)
	}
	if s.precision >= 0 {
		return nil, ExceptionNewf(ValueError, "Precision not allowed in integer format specifier")
	}
	if s.grouping == ',' && base != 10 {
		return nil, ExceptionNewf(ValueError, "Cannot specify ',' with '%c'.", s.kind)
	}
	if !s.alternate {
		prefix = ""
	}
	digits := new(big.Int).Abs(i).Text(base)
	if s.kind == 'X' {
		digits = strings.ToUpper(digits)
	}
	prefix = s.signOf(i.Sign() < 0) + prefix
	return s.pad(prefix, s.group(digits, every, len(prefix)), '>'), nil
}

// generalFloat formats like %g of C. The exponent is used from 10**limit.
func generalFloat(f float64, precision, limit int, keepZeros bool) string {
	if precision == 0 {
		precision = 1
		if limit < 1 {
			limit = 1
		}
	}
	text := strconv.FormatFloat(f, 'e', precision-1, 64)
	e := strings.IndexByte(text, 'e')
	exponent, _ := strconv.Atoi(text[e+1:])
	mantissa, suffix := text[:e], text[e:]
	if exponent >= -4 && exponent < limit {
		mantissa, suffix = strconv.FormatFloat(f, 'f', precision-1-exponent, 64), ""
	}
	if !keepZeros && strings.IndexByte(mantissa, '.') >= 0 {
		mantissa = strings.TrimRight(strings.TrimRight(mantissa, "0"), ".")
	}
	return mantissa + suffix
}

// floatRepr is the shortest text that gives the same float.
func floatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	text := strconv.FormatFloat(f, 'e', -1, 64)
	exponent, _ := strconv.Atoi(text[strings.IndexByte(text, 'e')+1:])
	if exponent >= -4 && exponent < 16 {
		text = strconv.FormatFloat(f, 'f', -1, 64)
		if strings.IndexByte(text, '.') < 0 {
			text += ".0"
		}
	}
	return text
}

func (s *formatSpec) formatFloat(v Object, f float64) (Object, error) {
	negative := math.Signbit(f) && !math.IsNaN(f)
	f = math.Abs(f)
	precision := s.precision
	if precision < 0 {
		precision = 6
	}
	suffix := ""
	kind := s.kind
	if kind >= 'A' && kind <= 'Z' {
		kind += 'a' - 'A'
	}
	if kind == '%' {
		f *= 100
		kind, suffix = 'f', "%"
	}

	var text string
	switch {
	case kind != 0 && strings.IndexByte("efgn", kind) < 0:
		return nil, s.unknown(v)
	case math.IsInf(f, 0):
		text = "inf"
	case math.IsNaN(f):
		text = "nan"
	case kind == 'e' || kind == 'f':
		text = strconv.FormatFloat(f, kind, precision, 64)
	case kind == 'g' || kind == 'n':
		limit := precision
		if limit == 0 {
			limit = 1
		}
		text = generalFloat(f, precision, limit, s.alternate)
	case s.precision < 0:
		text = floatRepr(f)
	default:
		text = generalFloat(f, precision, precision-1, s.alternate)
		if strings.IndexAny(text, ".e") < 0 {
			text += ".0"
		}
	}
	if s.kind >= 'A' && s.kind <= 'Z' {
		text = strings.ToUpper(text)
	}
	sign := s.signOf(negative)
	end := strings.IndexAny(text, ".eE")
	if end < 0 {
		end = len(text)
	}
	if s.grouping != 0 && !math.IsInf(f, 0) && !math.IsNaN(f) {
		text = s.group(text[:end], 3, len(sign)+len(text)-end+len(suffix)) + text[end:]
	}
	return s.pad(sign, text+suffix, '>'), nil
}

// Format returns the value as text, like the function format() of Python.
func Format(v Object, spec string) (Object, error) {
	if res, ok, err := TypeCall1(v, "__format__", String(spec)); ok {
		return res, err
	}
	if spec == "" {
		return Str(v)
	}

	switch v.(type) {
	case String, Bool, Int, *BigInt, Float:
	default:
		return nil, ExceptionNewf(TypeError, "unsupported format string passed to %s.__format__", v.Type().Name)
	}
	s, err := parseFormatSpec(spec)
	if err != nil {
		return nil, err
	}
	switch x := v.(type) {
	case String:
		if s.kind != 0 && s.kind != 's' {
			return nil, s.unknown(v)
		}
		if s.sign != 0 {
			return nil, ExceptionNewf(ValueError, "Sign not allowed in string format specifier")
		}
		if s.grouping != 0 {
			return nil, ExceptionNewf(ValueError, "Cannot specify '%c' with 's'.", s.grouping)
		}
		if s.align == '=' {
			if s.fill != '0' {
				return nil, ExceptionNewf(ValueError, "'=' alignment not allowed in string format specifier")
			}
			s.align = '<'
		}
		if length := x.len(); s.precision >= 0 && s.precision < length {
			x = x.slice(0, s.precision, length)
		}
		return s.pad("", string(x), '<'), nil
	case Bool:
		if x {
			return s.formatInt(v, big.NewInt(1))
		}
		return s.formatInt(v, big.NewInt(0))
	case Int:
		return s.formatInt(v, big.NewInt(int64(x)))
	case *BigInt:
		return s.formatInt(v, (*big.Int)(x))
	}
	return s.formatFloat(v, float64(v.(Float)))
}

// formatter runs str.format
type formatter struct {
	args   Tuple
	kwargs StringDict
	next   int  // the number of the next {}
	manual bool // whether a field with a number is used
}

// FormatString replaces the {} fields of a text, like str.format() of Python.
func FormatString(text string, args Tuple, kwargs StringDict) (Object, error) {
	f := &formatter{args: args, kwargs: kwargs}
	out, err := f.format(text, 2)
	if err != nil {
		return nil, err
	}
	return String(out), nil
}

func (f *formatter) format(text string, depth int) (string, error) {
	if depth == 0 {
		return "", ExceptionNewf(ValueError, "Max string recursion exceeded")
	}
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c != '{' && c != '}' {
			out.WriteByte(c)
			continue
		}
		if i+1 < len(text) && text[i+1] == c {
			out.WriteByte(c)
			i++
			continue
		}
		if c == '}' {
			return "", ExceptionNewf(ValueError, "Single '}' encountered in format string")
		}

		end, level, square := i+1, 1, false
		for ; end < len(text); end++ {
			switch text[end] {
			case '[':
				square = level == 1
			case ']':
				square = false
			case '{':
				if !square {
					level++
				}
			case '}':
				if !square {
					level--
				}
			}
			if level == 0 {
				break
			}
		}
		if level != 0 {
			if i+1 == len(text) {
				return "", ExceptionNewf(ValueError, "Single '{' encountered in format string")
			}
			return "", ExceptionNewf(ValueError, "expected '}' before end of string")
		}
		field, err := f.field(text[i+1:end], depth)
		if err != nil {
			return "", err
		}
		out.WriteString(field)
		if out.Len() > maxReprSize {
			return "", ExceptionNewf(MemoryError, "text is too long")
		}
		i = end
	}
	return out.String(), nil
}

// field formats the text between { and }: name!conversion:spec
func (f *formatter) field(text string, depth int) (string, error) {
	name, conversion, spec := text, "", ""
	square := false
loop:
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '[':
			square = true
		case c == ']':
			square = false
		case square:
		case c == ':':
			name, spec = text[:i], text[i+1:]
			break loop
		case c == '!':
			name = text[:i]
			rest := text[i+1:]
			if rest == "" || (len(rest) > 1 && rest[1] != ':') {
				return "", ExceptionNewf(ValueError, "expected ':' after conversion specifier")
			}
			conversion = rest[:1]
			if len(rest) > 1 {
				spec = rest[2:]
			}
			break loop
		}
	}

	value, err := f.lookup(name)
	if err != nil {
		return "", err
	}
	switch conversion {
	case "":
	case "s":
		value, err = Str(value)
	case "r", "a":
		value, err = Repr(value)
		if text, ok := value.(String); ok && conversion == "a" {
			value = String(StringEscape(text, true))
		}
	default:
		return "", ExceptionNewf(ValueError, "Unknown conversion specifier %s", conversion)
	}
	if err != nil {
		return "", err
	}

	if strings.IndexByte(spec, '{') >= 0 || strings.IndexByte(spec, '}') >= 0 {
		if spec, err = f.format(spec, depth-1); err != nil {
			return "", err
		}
	}
	res, err := Format(value, spec)
	if err != nil {
		return "", err
	}
	formatted, ok := res.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "__format__ must return a str, not %s", res.Type().Name)
	}
	return string(formatted), nil
}

// lookup returns the value of a name such as 0, price or blocks[2].name
func (f *formatter) lookup(name string) (Object, error) {
	end := strings.IndexAny(name, ".[")
	if end < 0 {
		end = len(name)
	}
	first, rest := name[:end], name[end:]

	var value Object
	number, err := strconv.Atoi(first)
	switch {
	case first == "":
		if f.manual {
			return nil, ExceptionNewf(ValueError, "cannot switch from manual field specification to automatic field numbering")
		}
		number = f.next
		f.next++
	case err == nil && number >= 0:
		if f.next > 0 {
			return nil, ExceptionNewf(ValueError, "cannot switch from automatic field numbering to manual field specification")
		}
		f.manual = true
	default:
		var ok bool
		if value, ok = f.kwargs[first]; !ok {
			return nil, keyError(String(first))
		}
	}
	if value == nil {
		if number >= len(f.args) {
			return nil, ExceptionNewf(IndexError, "Replacement index %d out of range for positional args tuple", number)
		}
		value = f.args[number]
	}

	for rest != "" {
		if rest[0] == '.' {
			end = strings.IndexAny(rest[1:], ".[") + 1
			if end == 0 {
				end = len(rest)
			}
			if end == 1 {
				return nil, ExceptionNewf(ValueError, "Empty attribute in format string")
			}
			if value, err = GetAttrString(value, rest[1:end]); err != nil {
				return nil, err
			}
			rest = rest[end:]
			continue
		}
		end = strings.IndexByte(rest, ']')
		if rest[0] != '[' || end < 0 {
			return nil, ExceptionNewf(ValueError, "Missing ']' in format string")
		}
		if end == 1 {
			return nil, ExceptionNewf(ValueError, "Empty attribute in format string")
		}
		var key Object = String(rest[1:end])
		if number, err := strconv.Atoi(rest[1:end]); err == nil && number >= 0 {
			key = Int(number)
		}
		if value, err = GetItem(value, key); err != nil {
			return nil, err
		}
		rest = rest[end+1:]
	}
	return value, nil
}

// formatPercent implements text % values
func formatPercent(text string, values Object) (Object, error) {
	args, isTuple := values.(Tuple)
	if !isTuple {
		args = Tuple{values}
	}
	next := func() (Object, error) {
		if len(args) == 0 {
			return nil, ExceptionNewf(TypeError, "not enough arguments for format string")
		}
		value := args[0]
		args = args[1:]
		return value, nil
	}
	usedDict := false

	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			out.WriteByte(text[i])
			continue
		}
		i++

		var value Object
		var err error
		if i < len(text) && text[i] == '(' {
			end := strings.IndexByte(text[i:], ')')
			if end < 0 {
				return nil, ExceptionNewf(ValueError, "incomplete format key")
			}
			dict, ok := values.(Mapping)
			if !ok {
				return nil, ExceptionNewf(TypeError, "format requires a mapping")
			}
			if value, err = mappingGetItem(dict, String(text[i+1:i+end])); err != nil {
				return nil, err
			}
			usedDict = true
			i += end + 1
		}

		s := &formatSpec{fill: ' ', align: '>', precision: -1}
		zero := false
	flags:
		for ; i < len(text); i++ {
			switch text[i] {
			case '-':
				s.align = '<'
			case '+':
				s.sign = '+'
			case ' ':
				if s.sign == 0 {
					s.sign = ' '
				}
			case '#':
				s.alternate = true
			case '0':
				zero = true
			default:
				break flags
			}
		}
		number := func() (int, error) {
			n := 0
			if i < len(text) && text[i] == '*' {
				i++
				value, err := next()
				if err != nil {
					return 0, err
				}
				if n, err = IndexInt(value); err != nil {
					return 0, err
				}
			} else {
				for ; i < len(text) && text[i] >= '0' && text[i] <= '9' && n <= maxFormatWidth; i++ {
					n = n*10 + int(text[i]-'0')
				}
			}
			if n > maxFormatWidth || n < -maxFormatWidth {
				return 0, ExceptionNewf(ValueError, "width too big")
			}
			return n, nil
		}
		if s.width, err = number(); err != nil {
			return nil, err
		}
		if s.width < 0 {
			s.width, s.align = -s.width, '<'
		}
		if i < len(text) && text[i] == '.' {
			i++
			if s.precision, err = number(); err != nil {
				return nil, err
			}
			if s.precision < 0 {
				s.precision = 0
			}
		}
		if i >= len(text) {
			return nil, ExceptionNewf(ValueError, "incomplete format")
		}
		kind := text[i]
		if kind == '%' {
			out.WriteByte('%')
			continue
		}
		if value == nil {
			if value, err = next(); err != nil {
				return nil, err
			}
		}
		field, err := s.percent(kind, value, zero)
		if err != nil {
			return nil, err
		}
		out.WriteString(string(field.(String)))
		if out.Len() > maxReprSize {
			return nil, ExceptionNewf(MemoryError, "text is too long")
		}
	}
	if _, isDict := values.(Mapping); len(args) > 0 && !usedDict && !(isDict && !isTuple) {
		return nil, ExceptionNewf(TypeError, "not all arguments converted during string formatting")
	}
	return String(out.String()), nil
}

func (s *formatSpec) percent(kind byte, value Object, zero bool) (Object, error) {
	number := func() {
		if zero && s.align != '<' {
			s.fill, s.align = '0', '='
		}
	}
	switch kind {
	case 's', 'r', 'a':
		var text string
		var err error
		if kind == 's' {
			text, err = StrAsString(value)
		} else {
			text, err = ReprAsString(value)
		}
		if err != nil {
			return nil, err
		}
		if kind == 'a' {
			text = StringEscape(String(text), true)
		}
		if length := String(text).len(); s.precision >= 0 && s.precision < length {
			text = string(String(text).slice(0, s.precision, length))
		}
		return s.pad("", text, '>'), nil
	case 'c':
		if text, ok := value.(String); ok {
			if text.len() != 1 {
				return nil, ExceptionNewf(TypeError, "%%c requires int or char")
			}
			return s.pad("", string(text), '>'), nil
		}
		s.kind = 'c'
	case 'd', 'i', 'u':
		s.kind = 'd'
		number()
		if f, ok := value.(Float); ok {
			var err error
			if value, err = MakeInt(f); err != nil {
				return nil, err
			}
		}
	case 'x', 'X', 'o':
		s.kind = kind
		number()
	case 'e', 'E', 'f', 'F', 'g', 'G':
		s.kind = kind
		number()
		f, err := FloatAsFloat64(value)
		if err != nil {
			return nil, ExceptionNewf(TypeError, "must be real number, not %s", value.Type().Name)
		}
		return s.formatFloat(value, f)
	default:
		return nil, ExceptionNewf(ValueError, "unsupported format character '%c'", kind)
	}

	i := new(big.Int)
	switch x := value.(type) {
	case Int:
		i.SetInt64(int64(x))
	case *BigInt:
		i = (*big.Int)(x)
	case Bool:
		if x {
			i.SetInt64(1)
		}
	default:
		return nil, ExceptionNewf(TypeError, "%%%c format: a number is required, not %s", kind, value.Type().Name)
	}
	if s.precision > 0 {
		// The precision is the least number of digits
		digits := &formatSpec{fill: '0', align: '=', width: s.precision, precision: -1, kind: s.kind}
		text, err := digits.formatInt(value, new(big.Int).Abs(i))
		if err != nil {
			return nil, err
		}
		return s.pad(s.signOf(i.Sign() < 0), string(text.(String)), '>'), nil
	}
	s.precision = -1
	return s.formatInt(value, i)
}
