// Package vm executes bytecode on a stack machine under strict limits.
package vm

import (
	"fmt"
	"math"
	"strconv"

	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
)

// Limits bounds what a program may consume.
type Limits struct {
	MaxSteps  int // instructions executed
	MaxOutput int // values printed
	MaxStack  int // values on the stack
}

// Execution is what a program did.
type Execution struct {
	Output    []string
	Variables []Variable // top-level variables, in order of declaration
	Steps     int
}

// Variable is the final value of a variable.
type Variable struct {
	Name  string
	Value float64
}

// Run executes a program produced by the compiler. On a runtime error, which is
// a *diag.Diagnostic, the returned Execution holds what happened before it.
func Run(program bytecode.Program, limits Limits) (Execution, error) {
	m := &machine{
		program:  program,
		limits:   limits,
		slots:    make([]float64, len(program.Variables)),
		assigned: make([]bool, len(program.Variables)),
	}

	err := m.run()
	return Execution{Output: m.output, Variables: m.variables(), Steps: m.steps}, err
}

type machine struct {
	program  bytecode.Program
	limits   Limits
	pc       int
	steps    int
	stack    []float64
	slots    []float64
	assigned []bool
	output   []string
}

func (m *machine) run() error {
	for {
		instruction := m.program.Instructions[m.pc]
		if m.steps == m.limits.MaxSteps {
			return fail(diag.InstructionLimitExceeded, instruction,
				fmt.Sprintf("program exceeded the limit of %d instructions", m.limits.MaxSteps))
		}
		m.steps++
		m.pc++

		if instruction.Op == bytecode.Halt {
			return nil
		}
		if err := m.execute(instruction); err != nil {
			return err
		}
	}
}

func (m *machine) execute(in bytecode.Instruction) error {
	switch in.Op {
	case bytecode.Const:
		return m.push(in, m.program.Constants[in.Operand])
	case bytecode.Load:
		return m.push(in, m.slots[in.Operand])
	case bytecode.Store:
		m.slots[in.Operand] = m.pop()
		m.assigned[in.Operand] = true
		return nil
	case bytecode.Neg:
		return m.push(in, -m.pop())
	case bytecode.Add, bytecode.Sub, bytecode.Mul, bytecode.Div:
		return m.arithmetic(in)
	case bytecode.Equal, bytecode.NotEqual, bytecode.Less,
		bytecode.LessOrEqual, bytecode.Greater, bytecode.GreaterOrEqual:
		return m.comparison(in)
	case bytecode.Jump:
		m.pc = in.Operand
		return nil
	case bytecode.JumpIfFalse:
		if m.pop() == 0 {
			m.pc = in.Operand
		}
		return nil
	case bytecode.Print:
		return m.print(in)
	default:
		panic(fmt.Sprintf("vm: unknown operation %q", in.Op))
	}
}

func (m *machine) arithmetic(in bytecode.Instruction) error {
	right, left := m.pop(), m.pop()

	var result float64
	switch in.Op {
	case bytecode.Add:
		result = left + right
	case bytecode.Sub:
		result = left - right
	case bytecode.Mul:
		result = left * right
	case bytecode.Div:
		if right == 0 {
			return fail(diag.DivisionByZero, in, "division by zero")
		}
		result = left / right
	}

	// Operands are always finite, so this check keeps infinities and NaN out.
	if math.IsInf(result, 0) {
		return fail(diag.NumberOverflow, in, "result is too large")
	}
	return m.push(in, result)
}

func (m *machine) comparison(in bytecode.Instruction) error {
	right, left := m.pop(), m.pop()

	var holds bool
	switch in.Op {
	case bytecode.Equal:
		holds = left == right
	case bytecode.NotEqual:
		holds = left != right
	case bytecode.Less:
		holds = left < right
	case bytecode.LessOrEqual:
		holds = left <= right
	case bytecode.Greater:
		holds = left > right
	case bytecode.GreaterOrEqual:
		holds = left >= right
	}

	if holds {
		return m.push(in, 1)
	}
	return m.push(in, 0)
}

func (m *machine) print(in bytecode.Instruction) error {
	if len(m.output) == m.limits.MaxOutput {
		return fail(diag.OutputLimitExceeded, in,
			fmt.Sprintf("program exceeded the limit of %d printed values", m.limits.MaxOutput))
	}
	m.output = append(m.output, FormatNumber(m.pop()))
	return nil
}

func (m *machine) push(in bytecode.Instruction, value float64) error {
	if len(m.stack) == m.limits.MaxStack {
		return fail(diag.StackOverflow, in,
			fmt.Sprintf("program exceeded the limit of %d values on the stack", m.limits.MaxStack))
	}
	m.stack = append(m.stack, value)
	return nil
}

// pop never finds an empty stack, because the compiler emits every operand
// before the instruction that consumes it.
func (m *machine) pop() float64 {
	top := len(m.stack) - 1
	value := m.stack[top]
	m.stack = m.stack[:top]
	return value
}

func (m *machine) variables() []Variable {
	var variables []Variable
	for slot, variable := range m.program.Variables {
		if variable.TopLevel && m.assigned[slot] {
			variables = append(variables, Variable{Name: variable.Name, Value: m.slots[slot]})
		}
	}
	return variables
}

// FormatNumber uses the shortest exact representation, switching to scientific
// notation only for extreme magnitudes.
func FormatNumber(value float64) string {
	magnitude := math.Abs(value)
	switch {
	case value == 0:
		return "0" // also hides the sign of negative zero
	case magnitude < 1e-6 || magnitude >= 1e21:
		return strconv.FormatFloat(value, 'e', -1, 64)
	default:
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
}

func fail(code diag.Code, in bytecode.Instruction, message string) error {
	return &diag.Diagnostic{Phase: diag.Runtime, Code: code, Message: message, Span: in.Span}
}
