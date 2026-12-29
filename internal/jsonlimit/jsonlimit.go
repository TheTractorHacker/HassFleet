// Package jsonlimit refuses JSON with very many values before it is decoded.
//
// A limit on bytes is not enough for what another machine sends: {} is two
// bytes and becomes a whole Go struct, so a few megabytes of them take
// hundreds of megabytes of memory.
package jsonlimit

import (
	"errors"
	"io"
)

// ErrTooMany is the answer to JSON with more values than allowed.
var ErrTooMany = errors.New("too many values in one message")

// counter counts the values of JSON that goes by in pieces: every object,
// every list and every comma outside a string.
type counter struct {
	left    int
	str     bool // inside a string
	escaped bool // the next byte of the string is escaped
}

// add counts p and reports false once there are too many values.
func (c *counter) add(p []byte) bool {
	for _, b := range p {
		switch {
		case c.escaped:
			c.escaped = false
		case c.str:
			c.escaped = b == '\\'
			c.str = b != '"'
		case b == '"':
			c.str = true
		case b == '{' || b == '[' || b == ',':
			c.left--
		}
	}
	return c.left >= 0
}

// Check returns ErrTooMany when raw holds more than max values.
func Check(raw []byte, max int) error {
	c := counter{left: max}
	if !c.add(raw) {
		return ErrTooMany
	}
	return nil
}

type reader struct {
	r io.Reader
	c counter
}

// Reader reads from r and fails with ErrTooMany once more than max values
// went by.
func Reader(r io.Reader, max int) io.Reader { return &reader{r: r, c: counter{left: max}} }

func (l *reader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if !l.c.add(p[:n]) {
		// Nothing of it is handed on: a decoder would use it first.
		return 0, ErrTooMany
	}
	return n, err
}
