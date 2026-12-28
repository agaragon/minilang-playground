// Package ast defines the syntax tree of a program.
package ast

import "github.com/agaragon/minilang-playground/backend/internal/lang/source"

// Program is the root of the tree.
type Program struct {
	Statements []Stmt
}

// Stmt is one of Let, Assign, Print or While.
type Stmt interface {
	isStmt()
	SourceSpan() source.Span
}

// Expr is one of Number, Variable, Negate or Binary.
type Expr interface{ isExpr() }

// Let declares a variable.
type Let struct {
	Name  Variable
	Value Expr
	Span  source.Span
}

// Assign changes a variable that already exists.
type Assign struct {
	Name  Variable
	Value Expr
	Span  source.Span
}

// Print outputs a value.
type Print struct {
	Value Expr
	Span  source.Span
}

// While repeats Body as long as Condition holds.
type While struct {
	Condition Comparison
	Body      Block
	Span      source.Span
}

// Block is a list of statements with its own scope.
type Block struct {
	Statements []Stmt
	Span       source.Span
}

// Comparison is not an Expr because the language has no boolean values.
type Comparison struct {
	Op    ComparisonOp
	Left  Expr
	Right Expr
	Span  source.Span
}

// Number is a numeric literal.
type Number struct {
	Value float64
	Span  source.Span
}

// Variable is a reference to a variable by name.
type Variable struct {
	Name string
	Span source.Span
}

// Negate is the unary minus.
type Negate struct {
	Operand Expr
	Span    source.Span
}

// Binary is an arithmetic operation.
type Binary struct {
	Op    BinaryOp
	Left  Expr
	Right Expr
	Span  source.Span
}

// BinaryOp is an arithmetic operator.
type BinaryOp string

const (
	Add      BinaryOp = "+"
	Subtract BinaryOp = "-"
	Multiply BinaryOp = "*"
	Divide   BinaryOp = "/"
)

// ComparisonOp is an operator allowed in a condition.
type ComparisonOp string

const (
	Equal          ComparisonOp = "=="
	NotEqual       ComparisonOp = "!="
	Less           ComparisonOp = "<"
	LessOrEqual    ComparisonOp = "<="
	Greater        ComparisonOp = ">"
	GreaterOrEqual ComparisonOp = ">="
)

func (Let) isStmt()    {}
func (Assign) isStmt() {}
func (Print) isStmt()  {}
func (While) isStmt()  {}

func (Number) isExpr()   {}
func (Variable) isExpr() {}
func (Negate) isExpr()   {}
func (Binary) isExpr()   {}

func (s Let) SourceSpan() source.Span    { return s.Span }
func (s Assign) SourceSpan() source.Span { return s.Span }
func (s Print) SourceSpan() source.Span  { return s.Span }
func (s While) SourceSpan() source.Span  { return s.Span }
