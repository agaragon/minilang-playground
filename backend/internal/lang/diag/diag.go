// Package diag describes errors found in a user's program.
package diag

import (
	"fmt"

	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

// Phase identifies the stage that found the error.
type Phase string

const (
	Lexer    Phase = "lexer"
	Parser   Phase = "parser"
	Compiler Phase = "compiler"
	Runtime  Phase = "runtime"
)

// Code is a stable, machine-readable identifier for a kind of error.
type Code string

const (
	UnexpectedCharacter Code = "unexpected_character"
	MalformedNumber     Code = "malformed_number"
	UnexpectedToken     Code = "unexpected_token"
	NumberOutOfRange    Code = "number_out_of_range"
	NestingTooDeep      Code = "nesting_too_deep"
	StatementTooLong    Code = "statement_too_long"

	UndeclaredVariable Code = "undeclared_variable"
	DuplicateVariable  Code = "duplicate_variable"

	DivisionByZero           Code = "division_by_zero"
	NumberOverflow           Code = "number_overflow"
	InstructionLimitExceeded Code = "instruction_limit_exceeded"
	OutputLimitExceeded      Code = "output_limit_exceeded"
	StackOverflow            Code = "stack_overflow"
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
