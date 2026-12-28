// Package source models the code a user submits and locations inside it.
package source

import (
	"errors"
	"unicode/utf8"
)

// MaxBytes is the largest program accepted.
const MaxBytes = 16 * 1024

var (
	ErrTooLarge    = errors.New("source code is too large")
	ErrInvalidUTF8 = errors.New("source code is not valid UTF-8")
)

// Source is an immutable program text. Values created by New are valid UTF-8
// and no longer than MaxBytes.
type Source struct {
	text string
}

// New validates text and wraps it in a Source.
func New(text string) (Source, error) {
	if len(text) > MaxBytes {
		return Source{}, ErrTooLarge
	}
	if !utf8.ValidString(text) {
		return Source{}, ErrInvalidUTF8
	}
	return Source{text: text}, nil
}

// Text returns the program text.
func (s Source) Text() string { return s.text }

// Position is a 1-based location. Column counts Unicode code points, so a tab
// or an accented letter advances it by one.
type Position struct {
	Line   int
	Column int
}

// Span is the region from Start up to, but not including, End.
type Span struct {
	Start Position
	End   Position
}
