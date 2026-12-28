// Package parser turns tokens into a syntax tree by recursive descent: each
// grammar rule is a method, and precedence comes from which rule calls which.
package parser

import (
	"fmt"
	"strconv"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/token"
)

// MaxNesting is how many parentheses, unary minuses and blocks can be open at
// once. It bounds recursion, since a Go program cannot recover from a stack
// overflow.
const MaxNesting = 100

// MaxOperators is how many arithmetic operators a statement can have. Each one
// makes the tree a level deeper, even without parentheses: "1 + 1 + 1" is
// (1 + 1) + 1. Together with MaxNesting, it bounds the depth of the tree for
// whoever walks or encodes it.
const MaxOperators = 1000

var additiveOps = map[token.Kind]ast.BinaryOp{
	token.Plus:  ast.Add,
	token.Minus: ast.Subtract,
}

var multiplicativeOps = map[token.Kind]ast.BinaryOp{
	token.Star:  ast.Multiply,
	token.Slash: ast.Divide,
}

var comparisonOps = map[token.Kind]ast.ComparisonOp{
	token.EqualEqual:   ast.Equal,
	token.BangEqual:    ast.NotEqual,
	token.Less:         ast.Less,
	token.LessEqual:    ast.LessOrEqual,
	token.Greater:      ast.Greater,
	token.GreaterEqual: ast.GreaterOrEqual,
}

// Parse builds the syntax tree for tokens, which must end with an EOF token as
// lexer.Tokenize guarantees. It stops at the first error, which is a
// *diag.Diagnostic.
func Parse(tokens []token.Token) (ast.Program, error) {
	p := &parser{tokens: tokens}

	statements, err := p.statementsUntil(token.EOF)
	if err != nil {
		return ast.Program{}, err
	}
	return ast.Program{Statements: statements}, nil
}

type parser struct {
	tokens    []token.Token
	pos       int
	nesting   int // levels open now
	operators int // arithmetic operators in the current statement
}

// statementsUntil parses { statement } and stops before the end token.
func (p *parser) statementsUntil(end token.Kind) ([]ast.Stmt, error) {
	var statements []ast.Stmt
	for !p.at(end) && !p.at(token.EOF) {
		stmt, err := p.statement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)
	}
	return statements, nil
}

// statement = let | assignment | print | while ;
func (p *parser) statement() (ast.Stmt, error) {
	p.operators = 0

	switch p.current().Kind {
	case token.Let:
		return p.let()
	case token.Identifier:
		return p.assignment()
	case token.Print:
		return p.print()
	case token.While:
		return p.while()
	default:
		return nil, p.unexpected("a statement")
	}
}

// let = "let" IDENTIFIER "=" expression ";" ;
func (p *parser) let() (ast.Stmt, error) {
	start := p.advance()

	name, value, err := p.binding()
	if err != nil {
		return nil, err
	}
	return ast.Let{Name: name, Value: value, Span: p.spanFrom(start)}, nil
}

// assignment = IDENTIFIER "=" expression ";" ;
func (p *parser) assignment() (ast.Stmt, error) {
	start := p.current()

	name, value, err := p.binding()
	if err != nil {
		return nil, err
	}
	return ast.Assign{Name: name, Value: value, Span: p.spanFrom(start)}, nil
}

// binding parses the part that let and assignment share.
func (p *parser) binding() (ast.Variable, ast.Expr, error) {
	name, err := p.expect(token.Identifier, "a variable name")
	if err != nil {
		return ast.Variable{}, nil, err
	}
	if _, err := p.expect(token.Assign, "'='"); err != nil {
		return ast.Variable{}, nil, err
	}
	value, err := p.finalExpression()
	if err != nil {
		return ast.Variable{}, nil, err
	}
	return variable(name), value, nil
}

// print = "print" expression ";" ;
func (p *parser) print() (ast.Stmt, error) {
	start := p.advance()

	value, err := p.finalExpression()
	if err != nil {
		return nil, err
	}
	return ast.Print{Value: value, Span: p.spanFrom(start)}, nil
}

// finalExpression parses the expression and semicolon that close a
// simple statement.
func (p *parser) finalExpression() (ast.Expr, error) {
	value, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.Semicolon, "';'"); err != nil {
		return nil, err
	}
	return value, nil
}

// while = "while" "(" condition ")" block ;
func (p *parser) while() (ast.Stmt, error) {
	start := p.advance()

	if _, err := p.expect(token.LeftParen, "'('"); err != nil {
		return nil, err
	}
	condition, err := p.condition()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RightParen, "')'"); err != nil {
		return nil, err
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	return ast.While{Condition: condition, Body: body, Span: p.spanFrom(start)}, nil
}

// block = "{" { statement } "}" ;
func (p *parser) block() (ast.Block, error) {
	start, err := p.expect(token.LeftBrace, "'{'")
	if err != nil {
		return ast.Block{}, err
	}
	if err := p.enter(start); err != nil {
		return ast.Block{}, err
	}
	defer p.leave()

	statements, err := p.statementsUntil(token.RightBrace)
	if err != nil {
		return ast.Block{}, err
	}
	if _, err := p.expect(token.RightBrace, "'}'"); err != nil {
		return ast.Block{}, err
	}
	return ast.Block{Statements: statements, Span: p.spanFrom(start)}, nil
}

// condition = expression ( "<" | "<=" | ">" | ">=" | "==" | "!=" ) expression ;
func (p *parser) condition() (ast.Comparison, error) {
	start := p.current()

	left, err := p.expression()
	if err != nil {
		return ast.Comparison{}, err
	}
	op, ok := comparisonOps[p.current().Kind]
	if !ok {
		return ast.Comparison{}, p.unexpected("a comparison operator")
	}
	p.advance()
	right, err := p.expression()
	if err != nil {
		return ast.Comparison{}, err
	}
	return ast.Comparison{Op: op, Left: left, Right: right, Span: p.spanFrom(start)}, nil
}

// expression = term { ( "+" | "-" ) term } ;
func (p *parser) expression() (ast.Expr, error) {
	return p.leftAssociative(additiveOps, p.term)
}

// term = unary { ( "*" | "/" ) unary } ;
func (p *parser) term() (ast.Expr, error) {
	return p.leftAssociative(multiplicativeOps, p.unary)
}

// leftAssociative parses operand { op operand }. The tree built so far becomes
// the left side of the next operation, so "a - b - c" means "(a - b) - c".
func (p *parser) leftAssociative(
	ops map[token.Kind]ast.BinaryOp,
	operand func() (ast.Expr, error),
) (ast.Expr, error) {
	start := p.current()

	left, err := operand()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := ops[p.current().Kind]
		if !ok {
			return left, nil
		}
		if p.operators == MaxOperators {
			return nil, fail(diag.StatementTooLong, p.current(),
				fmt.Sprintf("statement has more than %d arithmetic operators", MaxOperators))
		}
		p.operators++
		p.advance()

		right, err := operand()
		if err != nil {
			return nil, err
		}
		left = ast.Binary{Op: op, Left: left, Right: right, Span: p.spanFrom(start)}
	}
}

// unary = "-" unary | primary ;
func (p *parser) unary() (ast.Expr, error) {
	if !p.at(token.Minus) {
		return p.primary()
	}

	start := p.advance()
	if err := p.enter(start); err != nil {
		return nil, err
	}
	defer p.leave()

	operand, err := p.unary()
	if err != nil {
		return nil, err
	}
	return ast.Negate{Operand: operand, Span: p.spanFrom(start)}, nil
}

// primary = NUMBER | IDENTIFIER | "(" expression ")" ;
func (p *parser) primary() (ast.Expr, error) {
	switch p.current().Kind {
	case token.Number:
		return number(p.advance())
	case token.Identifier:
		return variable(p.advance()), nil
	case token.LeftParen:
		return p.group()
	default:
		return nil, p.unexpected("an expression")
	}
}

// group parses "(" expression ")". Parentheses leave no node in the tree: their
// effect is already in how the tree is grouped.
func (p *parser) group() (ast.Expr, error) {
	if err := p.enter(p.advance()); err != nil {
		return nil, err
	}
	defer p.leave()

	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RightParen, "')'"); err != nil {
		return nil, err
	}
	return expr, nil
}

func number(tok token.Token) (ast.Expr, error) {
	// The lexer guarantees the format, so the only possible failure is range.
	value, err := strconv.ParseFloat(tok.Lexeme, 64)
	if err != nil {
		return nil, fail(diag.NumberOutOfRange, tok, "number is too large")
	}
	return ast.Number{Value: value, Span: tok.Span}, nil
}

func variable(tok token.Token) ast.Variable {
	return ast.Variable{Name: tok.Lexeme, Span: tok.Span}
}

func (p *parser) current() token.Token { return p.tokens[p.pos] }

func (p *parser) at(kind token.Kind) bool { return p.current().Kind == kind }

// advance consumes and returns the current token. Callers never consume EOF.
func (p *parser) advance() token.Token {
	tok := p.current()
	p.pos++
	return tok
}

// expect consumes the current token if it has the given kind.
func (p *parser) expect(kind token.Kind, description string) (token.Token, error) {
	if !p.at(kind) {
		return token.Token{}, p.unexpected(description)
	}
	return p.advance(), nil
}

// spanFrom covers from start to the last consumed token.
func (p *parser) spanFrom(start token.Token) source.Span {
	return source.Span{Start: start.Span.Start, End: p.tokens[p.pos-1].Span.End}
}

// enter opens a nesting level, which the caller must close with leave.
func (p *parser) enter(opening token.Token) error {
	if p.nesting == MaxNesting {
		return fail(diag.NestingTooDeep, opening,
			fmt.Sprintf("code is nested more than %d levels deep", MaxNesting))
	}
	p.nesting++
	return nil
}

func (p *parser) leave() { p.nesting-- }

func (p *parser) unexpected(expected string) error {
	tok := p.current()
	found := "end of code"
	if tok.Kind != token.EOF {
		found = "'" + tok.Lexeme + "'"
	}
	return fail(diag.UnexpectedToken, tok, fmt.Sprintf("expected %s, found %s", expected, found))
}

func fail(code diag.Code, tok token.Token, message string) error {
	return &diag.Diagnostic{Phase: diag.Parser, Code: code, Message: message, Span: tok.Span}
}
