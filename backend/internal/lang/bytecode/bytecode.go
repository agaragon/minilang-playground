// Package bytecode defines the instruction set of the stack machine.
package bytecode

import "github.com/agaragon/minilang-playground/backend/internal/lang/source"

// Op is an operation code.
type Op string

const (
	Const Op = "CONST" // push Constants[operand]
	Load  Op = "LOAD"  // push the value of variable slot operand
	Store Op = "STORE" // pop into variable slot operand

	// Pop two values, the right one first, and push the result.
	Add Op = "ADD"
	Sub Op = "SUB"
	Mul Op = "MUL"
	Div Op = "DIV"

	Neg Op = "NEG" // pop a value and push its negation

	// Pop two values, the right one first, and push 1 if the comparison holds
	// or 0 if it does not.
	Equal          Op = "EQ"
	NotEqual       Op = "NE"
	Less           Op = "LT"
	LessOrEqual    Op = "LE"
	Greater        Op = "GT"
	GreaterOrEqual Op = "GE"

	Jump        Op = "JUMP"          // continue at instruction operand
	JumpIfFalse Op = "JUMP_IF_FALSE" // pop a value and jump if it is 0

	Print Op = "PRINT" // pop a value and output it
	Halt  Op = "HALT"  // end the program
)

// HasOperand reports whether instructions with this operation use Operand.
func (op Op) HasOperand() bool {
	switch op {
	case Const, Load, Store, Jump, JumpIfFalse:
		return true
	default:
		return false
	}
}

// Instruction is one step of the machine. Span is the code it came from, which
// lets runtime errors point at the source.
type Instruction struct {
	Op      Op
	Operand int
	Span    source.Span
}

// Variable describes a storage slot. Variables that share a name but live in
// different scopes have different slots.
type Variable struct {
	Name     string
	TopLevel bool // declared outside any block
}

// Program is a compiled program. It always ends with Halt.
type Program struct {
	Instructions []Instruction
	Constants    []float64
	Variables    []Variable // indexed by slot
}
