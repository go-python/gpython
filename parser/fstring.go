// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// f-strings
//
// f"{name!r:>{width}} is {age}" is compiled as "{0!r:>{1}} is {2}".format(name, width, age)

package parser

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/py"
)

// fString is an f-string literal. It is only used while parsing.
type fString struct {
	parts []fPart
}

// fPart is a part of an f-string: a text, or an expression.
type fPart struct {
	text       string
	expr       ast.Expr
	conversion string  // !r, !s, !a or nothing
	spec       []fPart // after the :
}

var fStringType = py.NewType("fstring", "")

// Type of this object
func (f *fString) Type() *py.Type { return fStringType }

// joinStrings returns the value of two literals after each other, or nil when they can not be joined.
func joinStrings(a, b py.Object) py.Object {
	if x, ok := a.(py.Bytes); ok {
		if y, ok := b.(py.Bytes); ok {
			return append(x, y...)
		}
		return nil
	}
	if x, ok := a.(py.String); ok {
		if y, ok := b.(py.String); ok {
			return x + y
		}
	}
	x, ok := asFString(a)
	if !ok {
		return nil
	}
	y, ok := asFString(b)
	if !ok {
		return nil
	}
	return &fString{parts: append(append([]fPart(nil), x.parts...), y.parts...)}
}

func asFString(v py.Object) (*fString, bool) {
	switch x := v.(type) {
	case *fString:
		return x, true
	case py.String:
		return &fString{parts: []fPart{{text: string(x)}}}, true
	}
	return nil, false
}

// expr returns the call of format that makes the text.
func (f *fString) expr(pos ast.Pos) ast.Expr {
	var template strings.Builder
	var args []ast.Expr
	writeParts(&template, &args, f.parts)
	base := ast.ExprBase{Pos: pos}
	return &ast.Call{
		ExprBase: base,
		Func: &ast.Attribute{
			ExprBase: base,
			Value:    &ast.Str{ExprBase: base, S: py.String(template.String())},
			Attr:     "format",
			Ctx:      ast.Load,
		},
		Args: args,
	}
}

func writeParts(template *strings.Builder, args *[]ast.Expr, parts []fPart) {
	for _, part := range parts {
		if part.expr == nil {
			template.WriteString(strings.NewReplacer("{", "{{", "}", "}}").Replace(part.text))
			continue
		}
		template.WriteString("{" + strconv.Itoa(len(*args)) + part.conversion)
		*args = append(*args, part.expr)
		if len(part.spec) > 0 {
			template.WriteByte(':')
			writeParts(template, args, part.spec)
		}
		template.WriteByte('}')
	}
}

// fStringParser splits the text of an f-string in its parts.
type fStringParser struct {
	text     string
	at       int
	raw      bool // no escapes
	filename string
	pos      ast.Pos
}

// parse reads parts until the end, or in the spec of an expression until its }.
func (p *fStringParser) parse(inSpec bool) (parts []fPart, err error) {
	var literal bytes.Buffer
	flush := func() error {
		if literal.Len() == 0 {
			return nil
		}
		text := &literal
		if !p.raw {
			if text, err = DecodeEscape(&literal, false); err != nil {
				return fmt.Errorf("Decode error: %v", err)
			}
		}
		parts = append(parts, fPart{text: text.String()})
		literal = bytes.Buffer{}
		return nil
	}

	for p.at < len(p.text) {
		c := p.text[p.at]
		doubled := !inSpec && p.at+1 < len(p.text) && p.text[p.at+1] == c
		switch {
		case c != '{' && c != '}':
			literal.WriteByte(c)
			p.at++
			// \N{name} and \{ : the character after a backslash is not special, except a brace
			if c == '\\' && p.at < len(p.text) && p.text[p.at] != '{' && p.text[p.at] != '}' {
				literal.WriteByte(p.text[p.at])
				p.at++
			}
		case doubled:
			literal.WriteByte(c)
			p.at += 2
		case c == '}':
			if inSpec {
				return parts, flush()
			}
			return nil, fmt.Errorf("f-string: single '}' is not allowed")
		default:
			if err := flush(); err != nil {
				return nil, err
			}
			p.at++
			field, err := p.field(inSpec)
			if err != nil {
				return nil, err
			}
			parts = append(parts, field...)
		}
	}
	if inSpec {
		return nil, fmt.Errorf("f-string: expecting '}'")
	}
	return parts, flush()
}

// field reads an expression, from after its { to after its }.
func (p *fStringParser) field(inSpec bool) ([]fPart, error) {
	start := p.at
	end, err := p.endOfExpression()
	if err != nil {
		return nil, err
	}
	source := p.text[start:end]
	p.at = end

	var parts []fPart
	debug := false
	if p.text[p.at] == '=' {
		// {x=} shows the expression as well
		p.at++
		for p.at < len(p.text) && (p.text[p.at] == ' ' || p.text[p.at] == '\t') {
			p.at++
		}
		parts = append(parts, fPart{text: p.text[start:p.at]})
		debug = true
	}
	if strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("f-string: empty expression not allowed")
	}
	field := fPart{}
	if field.expr, err = p.expression(source); err != nil {
		return nil, err
	}

	if p.at < len(p.text) && p.text[p.at] == '!' {
		if p.at+1 >= len(p.text) || strings.IndexByte("rsa", p.text[p.at+1]) < 0 {
			return nil, fmt.Errorf("f-string: invalid conversion character: expected 's', 'r', or 'a'")
		}
		field.conversion = p.text[p.at : p.at+2]
		p.at += 2
	}
	if p.at < len(p.text) && p.text[p.at] == ':' {
		if inSpec {
			return nil, fmt.Errorf("f-string: expressions nested too deeply")
		}
		p.at++
		if field.spec, err = p.parse(true); err != nil {
			return nil, err
		}
	} else if debug && field.conversion == "" {
		field.conversion = "!r"
	}
	if p.at >= len(p.text) || p.text[p.at] != '}' {
		return nil, fmt.Errorf("f-string: expecting '}'")
	}
	p.at++
	return append(parts, field), nil
}

// endOfExpression returns the position of the } : ! or = after an expression.
func (p *fStringParser) endOfExpression() (int, error) {
	depth := 0
	var quote byte
	for i := p.at; i < len(p.text); i++ {
		c := p.text[i]
		next := byte(0)
		if i+1 < len(p.text) {
			next = p.text[i+1]
		}
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '(' || c == '[' || c == '{':
			depth++
		case depth > 0:
			if c == ')' || c == ']' || c == '}' {
				depth--
			}
		case c == '}' || c == ':':
			return i, nil
		case c == '!':
			if next != '=' {
				return i, nil
			}
			i++
		case c == '<' || c == '>' || c == '=':
			if next == '=' {
				i++
			} else if c == '=' {
				return i, nil
			}
		case c == '#':
			return 0, fmt.Errorf("f-string expression part cannot include '#'")
		}
	}
	return 0, fmt.Errorf("f-string: expecting '}'")
}

func (p *fStringParser) expression(source string) (ast.Expr, error) {
	// The brackets allow spaces and new lines.
	lex, err := NewLex(strings.NewReader("("+source+")"), p.filename, py.EvalMode)
	if err != nil {
		return nil, err
	}
	lex.pos.Lineno = p.pos.Lineno - 1
	yyParse(lex)
	expression, ok := lex.mod.(*ast.Expression)
	if err := lex.ErrorReturn(); err != nil || !ok {
		return nil, fmt.Errorf("f-string: invalid syntax")
	}
	return expression.Body, nil
}
