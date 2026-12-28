package parser_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/lexer"
	"github.com/agaragon/minilang-playground/backend/internal/lang/parser"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

func TestParseExpressionGrouping(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{"number", "0.5", "0.5"},
		{"variable", "x", "x"},
		{"multiplication before addition", "2 + 3 * 4", "(2 + (3 * 4))"},
		{"multiplication first", "2 * 3 + 4", "((2 * 3) + 4)"},
		{"division before subtraction", "a - b / c", "(a - (b / c))"},
		{"subtraction is left associative", "10 - 3 - 2", "((10 - 3) - 2)"},
		{"division is left associative", "8 / 4 / 2", "((8 / 4) / 2)"},
		{"parentheses override precedence", "(2 + 3) * 4", "((2 + 3) * 4)"},
		{"parentheses override associativity", "10 - (3 - 2)", "(10 - (3 - 2))"},
		{"unary minus binds tighter than multiplication", "-a * b", "((-a) * b)"},
		{"unary minus on the right side", "2 * -3", "(2 * (-3))"},
		{"double negation", "--a", "(-(-a))"},
		{"negated group", "-(a + b)", "(-(a + b))"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(parse(t, "print "+tt.code+";")); got != "print "+tt.want+";" {
				t.Errorf("tree = %s, want print %s;", got, tt.want)
			}
		})
	}
}

func TestParseStatements(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{"empty program", "", ""},
		{"let", "let a = 1;", "let a = 1;"},
		{"assignment", "a = a + 1;", "a = (a + 1);"},
		{"several statements", "let a = 1; print a;", "let a = 1; print a;"},
		{"while", "while (i < 3) { print i; i = i + 1; }", "while (i < 3) { print i; i = (i + 1); }"},
		{"while with empty body", "while (1 == 2) {}", "while (1 == 2) {  }"},
		{"nested while", "while (a < 1) { while (b < 2) { print b; } }", "while (a < 1) { while (b < 2) { print b; } }"},
		{"condition compares whole expressions", "while (a + 1 >= b * 2) {}", "while ((a + 1) >= (b * 2)) {  }"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(parse(t, tt.code)); got != tt.want {
				t.Errorf("tree = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestParseComparisonOperators(t *testing.T) {
	operators := []ast.ComparisonOp{
		ast.Equal, ast.NotEqual, ast.Less, ast.LessOrEqual, ast.Greater, ast.GreaterOrEqual,
	}

	for _, op := range operators {
		t.Run(string(op), func(t *testing.T) {
			program := parse(t, fmt.Sprintf("while (a %s b) {}", op))
			if got := program.Statements[0].(ast.While).Condition.Op; got != op {
				t.Errorf("operator = %q, want %q", got, op)
			}
		})
	}
}

func TestParseSpans(t *testing.T) {
	got := parse(t, "let x =\n  (1 + 2) * -y;")

	want := ast.Program{Statements: []ast.Stmt{
		ast.Let{
			Name: ast.Variable{Name: "x", Span: span(1, 5, 1, 6)},
			Value: ast.Binary{
				Op: ast.Multiply,
				Left: ast.Binary{
					Op:    ast.Add,
					Left:  ast.Number{Value: 1, Span: span(2, 4, 2, 5)},
					Right: ast.Number{Value: 2, Span: span(2, 8, 2, 9)},
					Span:  span(2, 4, 2, 9),
				},
				Right: ast.Negate{
					Operand: ast.Variable{Name: "y", Span: span(2, 14, 2, 15)},
					Span:    span(2, 13, 2, 15),
				},
				Span: span(2, 3, 2, 15), // includes the opening parenthesis
			},
			Span: span(1, 1, 2, 16),
		},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("program = %+v\nwant %+v", got, want)
	}
}

func TestParseWhileSpans(t *testing.T) {
	loop := parse(t, "while (a < 1) {\n}").Statements[0].(ast.While)

	if want := span(1, 1, 2, 2); loop.Span != want {
		t.Errorf("while span = %v, want %v", loop.Span, want)
	}
	if want := span(1, 8, 1, 13); loop.Condition.Span != want {
		t.Errorf("condition span = %v, want %v", loop.Condition.Span, want)
	}
	if want := span(1, 15, 2, 2); loop.Body.Span != want {
		t.Errorf("body span = %v, want %v", loop.Body.Span, want)
	}
}

func TestParseRejectsUnexpectedTokens(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		message string
		span    source.Span
	}{
		{"missing expression", "let x = ;", "expected an expression, found ';'", span(1, 9, 1, 10)},
		{"missing right operand", "print 1 + * 2;", "expected an expression, found '*'", span(1, 11, 1, 12)},
		{"code ends too early", "print 2 +", "expected an expression, found end of code", span(1, 10, 1, 10)},
		{"missing semicolon", "let a = 1\nprint a;", "expected ';', found 'print'", span(2, 1, 2, 6)},
		{"missing variable name", "let = 1;", "expected a variable name, found '='", span(1, 5, 1, 6)},
		{"keyword as variable name", "let while = 1;", "expected a variable name, found 'while'", span(1, 5, 1, 10)},
		{"missing equals in let", "let a 1;", "expected '=', found '1'", span(1, 7, 1, 8)},
		{"expression as statement", "a + 1;", "expected '=', found '+'", span(1, 3, 1, 4)},
		{"statement cannot start with a number", "1 + 2;", "expected a statement, found '1'", span(1, 1, 1, 2)},
		{"unclosed parenthesis", "print (1 + 2;", "expected ')', found ';'", span(1, 13, 1, 14)},
		{"extra closing brace", "}", "expected a statement, found '}'", span(1, 1, 1, 2)},
		{"unclosed block", "while (1 < 2) { print 1;", "expected '}', found end of code", span(1, 25, 1, 25)},
		{"while without parentheses", "while a < 1 {}", "expected '(', found 'a'", span(1, 7, 1, 8)},
		{"while without block", "while (a < 1) print a;", "expected '{', found 'print'", span(1, 15, 1, 20)},
		{"condition without comparison", "while (a) {}", "expected a comparison operator, found ')'", span(1, 9, 1, 10)},
		{"chained comparison", "while (1 < 2 < 3) {}", "expected ')', found '<'", span(1, 14, 1, 15)},
		{"comparison is not a value", "let x = 1 < 2;", "expected ';', found '<'", span(1, 11, 1, 12)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := diag.Diagnostic{
				Phase: diag.Parser, Code: diag.UnexpectedToken, Message: tt.message, Span: tt.span,
			}
			if got := parseError(t, tt.code); got != want {
				t.Errorf("diagnostic = %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseRejectsNumberOutOfRange(t *testing.T) {
	want := diag.Diagnostic{
		Phase: diag.Parser, Code: diag.NumberOutOfRange,
		Message: "number is too large", Span: span(1, 7, 1, 407),
	}
	if got := parseError(t, "print "+strings.Repeat("9", 400)+";"); got != want {
		t.Errorf("diagnostic = %+v, want %+v", got, want)
	}
}

func TestParseLimitsNesting(t *testing.T) {
	const loop = "while (1 < 2) { "

	nested := map[string]func(levels int) string{
		"parentheses": func(n int) string {
			return "print " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n) + ";"
		},
		"unary minus": func(n int) string { return "print " + strings.Repeat("-", n) + "1;" },
		"blocks":      func(n int) string { return strings.Repeat(loop, n) + strings.Repeat("}", n) },
		"mixed": func(n int) string {
			return strings.Repeat(loop, n-2) + "print -(1);" + strings.Repeat("}", n-2)
		},
	}

	for name, code := range nested {
		t.Run(name, func(t *testing.T) {
			parse(t, code(parser.MaxNesting))

			if got := parseError(t, code(parser.MaxNesting+1)); got.Code != diag.NestingTooDeep {
				t.Errorf("code = %q, want %q", got.Code, diag.NestingTooDeep)
			}
		})
	}
}

func TestParseNestingErrorPointsAtOpeningToken(t *testing.T) {
	want := diag.Diagnostic{
		Phase: diag.Parser, Code: diag.NestingTooDeep,
		Message: "code is nested more than 100 levels deep", Span: span(1, 107, 1, 108),
	}
	if got := parseError(t, "print "+strings.Repeat("(", 500)); got != want {
		t.Errorf("diagnostic = %+v, want %+v", got, want)
	}
}

func TestParseNestingCountsOnlyOpenLevels(t *testing.T) {
	parse(t, strings.Repeat("print -(1);", 2*parser.MaxNesting))
}

func TestParseLimitsOperatorsPerStatement(t *testing.T) {
	sum := func(operators int) string { return "print 1" + strings.Repeat("+1", operators) + ";" }

	parse(t, sum(parser.MaxOperators)+sum(parser.MaxOperators)) // counted per statement

	want := diag.Diagnostic{
		Phase: diag.Parser, Code: diag.StatementTooLong,
		Message: "statement has more than 1000 arithmetic operators", Span: span(1, 2008, 1, 2009),
	}
	if got := parseError(t, sum(parser.MaxOperators+1)); got != want {
		t.Errorf("diagnostic = %+v, want %+v", got, want)
	}
}

// FuzzParse checks that any token list from the lexer yields either a program
// or a diagnostic from the parser.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{"", "let a = -(1 + 2) * 3;", "while (a < 1) { a = a + 1; }", "print (", "}"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, code string) {
		src, err := source.New(code)
		if err != nil {
			t.Skip()
		}
		tokens, err := lexer.Tokenize(src)
		if err != nil {
			t.Skip()
		}

		if _, err := parser.Parse(tokens); err != nil {
			var d *diag.Diagnostic
			if !errors.As(err, &d) || d.Phase != diag.Parser {
				t.Fatalf("error %v is not a parser diagnostic", err)
			}
		}
	})
}

func parse(t *testing.T, code string) ast.Program {
	t.Helper()
	program, err := parseCode(t, code)
	if err != nil {
		t.Fatalf("Parse(%q) unexpected error: %v", code, err)
	}
	return program
}

func parseError(t *testing.T, code string) diag.Diagnostic {
	t.Helper()
	_, err := parseCode(t, code)

	var d *diag.Diagnostic
	if !errors.As(err, &d) {
		t.Fatalf("Parse(%q) error = %v, want a *diag.Diagnostic", code, err)
	}
	return *d
}

func parseCode(t *testing.T, code string) (ast.Program, error) {
	t.Helper()
	src, err := source.New(code)
	if err != nil {
		t.Fatalf("source.New(%q) unexpected error: %v", code, err)
	}
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("Tokenize(%q) unexpected error: %v", code, err)
	}
	return parser.Parse(tokens)
}

// format renders a tree with explicit parentheses, which makes grouping visible.
func format(node any) string {
	switch n := node.(type) {
	case ast.Program:
		return formatAll(n.Statements)
	case ast.Let:
		return fmt.Sprintf("let %s = %s;", n.Name.Name, format(n.Value))
	case ast.Assign:
		return fmt.Sprintf("%s = %s;", n.Name.Name, format(n.Value))
	case ast.Print:
		return fmt.Sprintf("print %s;", format(n.Value))
	case ast.While:
		return fmt.Sprintf("while (%s %s %s) { %s }",
			format(n.Condition.Left), n.Condition.Op, format(n.Condition.Right), formatAll(n.Body.Statements))
	case ast.Number:
		return fmt.Sprint(n.Value)
	case ast.Variable:
		return n.Name
	case ast.Negate:
		return fmt.Sprintf("(-%s)", format(n.Operand))
	case ast.Binary:
		return fmt.Sprintf("(%s %s %s)", format(n.Left), n.Op, format(n.Right))
	default:
		return fmt.Sprintf("<unknown node %T>", node)
	}
}

func formatAll(statements []ast.Stmt) string {
	parts := make([]string, len(statements))
	for i, stmt := range statements {
		parts[i] = format(stmt)
	}
	return strings.Join(parts, " ")
}

func span(startLine, startColumn, endLine, endColumn int) source.Span {
	return source.Span{
		Start: source.Position{Line: startLine, Column: startColumn},
		End:   source.Position{Line: endLine, Column: endColumn},
	}
}
