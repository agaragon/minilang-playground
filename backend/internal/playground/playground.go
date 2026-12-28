// Package playground runs user programs through every phase of the language.
package playground

import (
	"errors"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/compiler"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/lexer"
	"github.com/agaragon/minilang-playground/backend/internal/lang/parser"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/token"
	"github.com/agaragon/minilang-playground/backend/internal/lang/vm"
)

// DefaultLimits lets any example finish while a runaway program stops within
// milliseconds. The parser's nesting limit keeps the stack below MaxStack.
var DefaultLimits = vm.Limits{MaxSteps: 100_000, MaxOutput: 1_000, MaxStack: 256}

// Result holds what each phase produced. When a phase fails, Diagnostic says
// why and the results of the phases after it are nil.
type Result struct {
	Tokens     []token.Token
	Program    *ast.Program
	Bytecode   *bytecode.Program
	Execution  *vm.Execution // also present when the program fails at runtime
	Diagnostic *diag.Diagnostic
}

// Service runs programs. It keeps no state between runs.
type Service struct {
	limits vm.Limits
}

// NewService returns a Service that enforces limits on every run.
func NewService(limits vm.Limits) Service {
	return Service{limits: limits}
}

// Run executes code. An error in the program is part of the Result; the
// returned error means that code could not be accepted at all.
func (s Service) Run(code string) (Result, error) {
	src, err := source.New(code)
	if err != nil {
		return Result{}, err
	}

	var result Result
	if err := s.runPhases(src, &result); err != nil && !errors.As(err, &result.Diagnostic) {
		return Result{}, err
	}
	return result, nil
}

func (s Service) runPhases(src source.Source, result *Result) error {
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		return err
	}
	result.Tokens = tokens

	program, err := parser.Parse(tokens)
	if err != nil {
		return err
	}
	result.Program = &program

	code, err := compiler.Compile(program)
	if err != nil {
		return err
	}
	result.Bytecode = &code

	execution, err := vm.Run(code, s.limits)
	result.Execution = &execution
	return err
}
