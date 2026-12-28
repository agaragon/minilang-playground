// Package diag describes errors found in a user's program.
package diag

import (
	"fmt"

	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

// Phase identifies the stage that found the error.
type Phase string

const Lexer Phase = "lexer"

// Code is a stable, machine-readable identifier for a kind of error.
type Code string

const (
	UnexpectedCharacter Code = "unexpected_character"
	MalformedNumber     Code = "malformed_number"
)

// Diagnostic is an error in the user's program, as opposed to a failure of the
// service itself.
type Diagnostic struct {
	Phase   Phase
	Code    Code
	Message string
	Span    source.Span
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s error at %d:%d: %s", d.Phase, d.Span.Start.Line, d.Span.Start.Column, d.Message)
}
