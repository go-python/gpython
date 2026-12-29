// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Writer object

package py

import "io"

var WriterType = NewType("writer", "Writes text to the program that runs the script")

// Writer is a file that can only be written to, such as sys.stdout with ContextOpts.Stdout.
type Writer struct {
	w io.Writer
}

// NewWriter returns a file that writes to w.
func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

// Type of this object
func (w *Writer) Type() *Type { return WriterType }

func init() {
	WriterType.Dict["write"] = MustNewMethod("write", func(self Object, value Object) (Object, error) {
		text, ok := value.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "write() argument must be str, not %s", value.Type().Name)
		}
		if _, err := io.WriteString(self.(*Writer).w, string(text)); err != nil {
			return nil, ExceptionNewf(OSError, "%s", err)
		}
		return Int(text.len()), nil
	}, 0, "write(text) -> the number of characters")
	WriterType.Dict["flush"] = MustNewMethod("flush", func(self Object) (Object, error) {
		return None, nil
	}, 0, "flush()")
}
