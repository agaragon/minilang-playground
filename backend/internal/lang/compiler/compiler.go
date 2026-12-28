// Package compiler turns a syntax tree into bytecode and resolves variables.
package compiler

import (
	"fmt"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

var binaryOps = map[ast.BinaryOp]bytecode.Op{
	ast.Add:      bytecode.Add,
	ast.Subtract: bytecode.Sub,
	ast.Multiply: bytecode.Mul,
	ast.Divide:   bytecode.Div,
}

var comparisonOps = map[ast.ComparisonOp]bytecode.Op{
	ast.Equal:          bytecode.Equal,
	ast.NotEqual:       bytecode.NotEqual,
	ast.Less:           bytecode.Less,
	ast.LessOrEqual:    bytecode.LessOrEqual,
	ast.Greater:        bytecode.Greater,
	ast.GreaterOrEqual: bytecode.GreaterOrEqual,
}

// Compile translates program into bytecode. It stops at the first error, which
// is a *diag.Diagnostic.
func Compile(program ast.Program) (bytecode.Program, error) {
	c := &compiler{constants: map[float64]int{}}

	if err := c.scope(program.Statements); err != nil {
		return bytecode.Program{}, err
	}
	c.emit(bytecode.Halt, 0, endOf(program))
	return c.out, nil
}

type compiler struct {
	out       bytecode.Program
	constants map[float64]int  // value -> index in out.Constants
	scopes    []map[string]int // name -> slot, innermost scope last
}

// scope compiles statements whose declarations vanish at the end.
func (c *compiler) scope(statements []ast.Stmt) error {
	c.scopes = append(c.scopes, map[string]int{})
	defer func() { c.scopes = c.scopes[:len(c.scopes)-1] }()

	for _, stmt := range statements {
		if err := c.statement(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (c *compiler) statement(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case ast.Let:
		return c.let(s)
	case ast.Assign:
		return c.assign(s)
	case ast.Print:
		if err := c.expression(s.Value); err != nil {
			return err
		}
		c.emit(bytecode.Print, 0, s.Span)
		return nil
	case ast.While:
		return c.while(s)
	default:
		panic(fmt.Sprintf("compiler: unknown statement %T", stmt))
	}
}

// let compiles the value before declaring the name, so that "let a = a;" does
// not refer to itself.
func (c *compiler) let(s ast.Let) error {
	if err := c.expression(s.Value); err != nil {
		return err
	}
	slot, err := c.declare(s.Name)
	if err != nil {
		return err
	}
	c.emit(bytecode.Store, slot, s.Span)
	return nil
}

func (c *compiler) assign(s ast.Assign) error {
	slot, err := c.resolve(s.Name)
	if err != nil {
		return err
	}
	if err := c.expression(s.Value); err != nil {
		return err
	}
	c.emit(bytecode.Store, slot, s.Span)
	return nil
}

// while compiles to:
//
//	start: <condition>
//	       JUMP_IF_FALSE end
//	       <body>
//	       JUMP start
//	end:
func (c *compiler) while(s ast.While) error {
	start := c.nextAddress()
	if err := c.condition(s.Condition); err != nil {
		return err
	}
	exit := c.nextAddress()
	c.emit(bytecode.JumpIfFalse, 0, s.Condition.Span) // target patched below

	if err := c.scope(s.Body.Statements); err != nil {
		return err
	}
	c.emit(bytecode.Jump, start, s.Condition.Span)
	c.out.Instructions[exit].Operand = c.nextAddress()
	return nil
}

func (c *compiler) condition(cond ast.Comparison) error {
	return c.operation(comparisonOps[cond.Op], cond.Left, cond.Right, cond.Span)
}

func (c *compiler) expression(expr ast.Expr) error {
	switch e := expr.(type) {
	case ast.Number:
		c.emit(bytecode.Const, c.constant(e.Value), e.Span)
		return nil
	case ast.Variable:
		slot, err := c.resolve(e)
		if err != nil {
			return err
		}
		c.emit(bytecode.Load, slot, e.Span)
		return nil
	case ast.Negate:
		if err := c.expression(e.Operand); err != nil {
			return err
		}
		c.emit(bytecode.Neg, 0, e.Span)
		return nil
	case ast.Binary:
		return c.operation(binaryOps[e.Op], e.Left, e.Right, e.Span)
	default:
		panic(fmt.Sprintf("compiler: unknown expression %T", expr))
	}
}

// operation emits both operands and then the operator that consumes them.
func (c *compiler) operation(op bytecode.Op, left, right ast.Expr, span source.Span) error {
	if err := c.expression(left); err != nil {
		return err
	}
	if err := c.expression(right); err != nil {
		return err
	}
	c.emit(op, 0, span)
	return nil
}

// declare creates a slot for name in the innermost scope.
func (c *compiler) declare(name ast.Variable) (int, error) {
	scope := c.scopes[len(c.scopes)-1]
	if _, exists := scope[name.Name]; exists {
		return 0, fail(diag.DuplicateVariable, name, "variable '%s' is already declared in this block")
	}

	slot := len(c.out.Variables)
	scope[name.Name] = slot
	c.out.Variables = append(c.out.Variables, bytecode.Variable{
		Name:     name.Name,
		TopLevel: len(c.scopes) == 1,
	})
	return slot, nil
}

// resolve finds the slot of name, searching from the innermost scope outwards.
func (c *compiler) resolve(name ast.Variable) (int, error) {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if slot, ok := c.scopes[i][name.Name]; ok {
			return slot, nil
		}
	}
	return 0, fail(diag.UndeclaredVariable, name, "variable '%s' is not declared")
}

// constant returns the index of value, adding it on first use.
func (c *compiler) constant(value float64) int {
	if index, ok := c.constants[value]; ok {
		return index
	}
	index := len(c.out.Constants)
	c.constants[value] = index
	c.out.Constants = append(c.out.Constants, value)
	return index
}

func (c *compiler) emit(op bytecode.Op, operand int, span source.Span) {
	c.out.Instructions = append(c.out.Instructions, bytecode.Instruction{Op: op, Operand: operand, Span: span})
}

func (c *compiler) nextAddress() int { return len(c.out.Instructions) }

func fail(code diag.Code, name ast.Variable, format string) error {
	return &diag.Diagnostic{
		Phase:   diag.Compiler,
		Code:    code,
		Message: fmt.Sprintf(format, name.Name),
		Span:    name.Span,
	}
}

// endOf is an empty span right after the last statement.
func endOf(program ast.Program) source.Span {
	end := source.Position{Line: 1, Column: 1}
	if n := len(program.Statements); n > 0 {
		end = program.Statements[n-1].SourceSpan().End
	}
	return source.Span{Start: end, End: end}
}
