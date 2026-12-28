package compiler_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/compiler"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/lexer"
	"github.com/agaragon/minilang-playground/backend/internal/lang/parser"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

func TestCompileInstructions(t *testing.T) {
	tests := []struct {
		name string
		code string
		want []string
	}{
		{"empty program", "", []string{"HALT"}},
		{"operands come before the operator", "print 2 + 3 * 4;", []string{
			"CONST 0", "CONST 1", "CONST 2", "MUL", "ADD", "PRINT", "HALT",
		}},
		{"left operand first", "print 8 / 4 - 1;", []string{
			"CONST 0", "CONST 1", "DIV", "CONST 2", "SUB", "PRINT", "HALT",
		}},
		{"negation", "print -1;", []string{"CONST 0", "NEG", "PRINT", "HALT"}},
		{"variables", "let a = 1; let b = a; a = b;", []string{
			"CONST 0", "STORE 0", "LOAD 0", "STORE 1", "LOAD 1", "STORE 0", "HALT",
		}},
		{"while", "while (1 < 2) { print 3; } print 4;", []string{
			"CONST 0", "CONST 1", "LT", "JUMP_IF_FALSE 7",
			"CONST 2", "PRINT", "JUMP 0",
			"CONST 3", "PRINT", "HALT",
		}},
		{"nested while", "while (1 < 2) { while (1 < 2) {} }", []string{
			"CONST 0", "CONST 1", "LT", "JUMP_IF_FALSE 10",
			"CONST 0", "CONST 1", "LT", "JUMP_IF_FALSE 9", "JUMP 4",
			"JUMP 0", "HALT",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := listing(compile(t, tt.code)); !slices.Equal(got, tt.want) {
				t.Errorf("instructions = %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestCompileComparisonOperators(t *testing.T) {
	want := map[string]bytecode.Op{
		"==": bytecode.Equal, "!=": bytecode.NotEqual,
		"<": bytecode.Less, "<=": bytecode.LessOrEqual,
		">": bytecode.Greater, ">=": bytecode.GreaterOrEqual,
	}

	for symbol, op := range want {
		t.Run(symbol, func(t *testing.T) {
			program := compile(t, fmt.Sprintf("while (1 %s 2) {}", symbol))
			if got := program.Instructions[2].Op; got != op {
				t.Errorf("op = %s, want %s", got, op)
			}
		})
	}
}

func TestCompileReusesConstants(t *testing.T) {
	got := compile(t, "print 5 + 5 + 5.0 + 7;").Constants
	if want := []float64{5, 7}; !slices.Equal(got, want) {
		t.Errorf("constants = %v, want %v", got, want)
	}
}

func TestCompileScopes(t *testing.T) {
	// The inner "a" reads the outer one in its own initializer, then hides it
	// until the block ends.
	program := compile(t, "let a = 1; while (a < 1) { let a = a; a = a; } print a;")

	wantVariables := []bytecode.Variable{{Name: "a", TopLevel: true}, {Name: "a", TopLevel: false}}
	if !slices.Equal(program.Variables, wantVariables) {
		t.Errorf("variables = %v, want %v", program.Variables, wantVariables)
	}

	wantCode := []string{
		"CONST 0", "STORE 0",
		"LOAD 0", "CONST 0", "LT", "JUMP_IF_FALSE 11",
		"LOAD 0", "STORE 1", "LOAD 1", "STORE 1", "JUMP 2",
		"LOAD 0", "PRINT", "HALT",
	}
	if got := listing(program); !slices.Equal(got, wantCode) {
		t.Errorf("instructions = %v\nwant %v", got, wantCode)
	}
}

func TestCompileKeepsSourceSpans(t *testing.T) {
	program := compile(t, "print 1 / 0;")

	want := []source.Span{
		span(1, 7, 1, 8), span(1, 11, 1, 12), span(1, 7, 1, 12), span(1, 1, 1, 13), span(1, 13, 1, 13),
	}
	for i, instruction := range program.Instructions {
		if instruction.Span != want[i] {
			t.Errorf("%s span = %v, want %v", instruction.Op, instruction.Span, want[i])
		}
	}
}

func TestCompileErrors(t *testing.T) {
	undeclared := func(name string, at source.Span) diag.Diagnostic {
		return diag.Diagnostic{
			Phase: diag.Compiler, Code: diag.UndeclaredVariable,
			Message: "variable '" + name + "' is not declared", Span: at,
		}
	}
	duplicate := func(name string, at source.Span) diag.Diagnostic {
		return diag.Diagnostic{
			Phase: diag.Compiler, Code: diag.DuplicateVariable,
			Message: "variable '" + name + "' is already declared in this block", Span: at,
		}
	}

	tests := []struct {
		name string
		code string
		want diag.Diagnostic
	}{
		{"undeclared in print", "print x;", undeclared("x", span(1, 7, 1, 8))},
		{"undeclared on the right side", "let a = 1;\nprint a + b;", undeclared("b", span(2, 11, 2, 12))},
		{"undeclared under negation", "print -x;", undeclared("x", span(1, 8, 1, 9))},
		{"undeclared in assignment target", "x = 1;", undeclared("x", span(1, 1, 1, 2))},
		{"undeclared in assignment value", "let a = 1; a = b;", undeclared("b", span(1, 16, 1, 17))},
		{"undeclared in condition", "while (x < 1) {}", undeclared("x", span(1, 8, 1, 9))},
		{"used before declaration", "print a; let a = 1;", undeclared("a", span(1, 7, 1, 8))},
		{"used in its own initializer", "let a = a;", undeclared("a", span(1, 9, 1, 10))},
		{"used after its block", "while (1 < 1) { let a = 1; }\nprint a;", undeclared("a", span(2, 7, 2, 8))},
		{"declared twice", "let a = 1; let a = 2;", duplicate("a", span(1, 16, 1, 17))},
		{"declared twice in a block", "while (1 < 2) { let a = 1; let a = 2; }", duplicate("a", span(1, 32, 1, 33))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compiler.Compile(parse(t, tt.code))

			var got *diag.Diagnostic
			if !errors.As(err, &got) {
				t.Fatalf("Compile() error = %v, want a *diag.Diagnostic", err)
			}
			if *got != tt.want {
				t.Errorf("diagnostic = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func compile(t *testing.T, code string) bytecode.Program {
	t.Helper()
	program, err := compiler.Compile(parse(t, code))
	if err != nil {
		t.Fatalf("Compile(%q) unexpected error: %v", code, err)
	}
	return program
}

func parse(t *testing.T, code string) ast.Program {
	t.Helper()
	src, err := source.New(code)
	if err != nil {
		t.Fatalf("source.New(%q) unexpected error: %v", code, err)
	}
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("Tokenize(%q) unexpected error: %v", code, err)
	}
	program, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("Parse(%q) unexpected error: %v", code, err)
	}
	return program
}

func listing(program bytecode.Program) []string {
	lines := make([]string, len(program.Instructions))
	for i, instruction := range program.Instructions {
		lines[i] = string(instruction.Op)
		if instruction.Op.HasOperand() {
			lines[i] += fmt.Sprintf(" %d", instruction.Operand)
		}
	}
	return lines
}

func span(startLine, startColumn, endLine, endColumn int) source.Span {
	return source.Span{
		Start: source.Position{Line: startLine, Column: startColumn},
		End:   source.Position{Line: endLine, Column: endColumn},
	}
}
