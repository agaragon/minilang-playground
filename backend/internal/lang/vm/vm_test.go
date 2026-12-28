package vm_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/vm"
)

var limits = vm.Limits{MaxSteps: 100, MaxOutput: 5, MaxStack: 4}

// at marks an instruction so that tests can check which one an error blames.
var at = source.Span{
	Start: source.Position{Line: 3, Column: 7},
	End:   source.Position{Line: 3, Column: 12},
}

func TestRunOperations(t *testing.T) {
	tests := []struct {
		op          bytecode.Op
		left, right float64
		want        string
	}{
		{bytecode.Add, 7, 2, "9"},
		{bytecode.Sub, 7, 2, "5"},
		{bytecode.Mul, 7, 2, "14"},
		{bytecode.Div, 7, 2, "3.5"},
		{bytecode.Equal, 1, 1, "1"},
		{bytecode.Equal, 1, 2, "0"},
		{bytecode.NotEqual, 1, 2, "1"},
		{bytecode.NotEqual, 1, 1, "0"},
		{bytecode.Less, 1, 2, "1"},
		{bytecode.Less, 1, 1, "0"},
		{bytecode.LessOrEqual, 1, 1, "1"},
		{bytecode.LessOrEqual, 2, 1, "0"},
		{bytecode.Greater, 2, 1, "1"},
		{bytecode.Greater, 1, 1, "0"},
		{bytecode.GreaterOrEqual, 1, 1, "1"},
		{bytecode.GreaterOrEqual, 1, 2, "0"},
	}

	for _, tt := range tests {
		t.Run(string(tt.op)+" "+tt.want, func(t *testing.T) {
			got := run(t, binary(tt.op, tt.left, tt.right)).Output
			if !slices.Equal(got, []string{tt.want}) {
				t.Errorf("%v %s %v = %v, want %s", tt.left, tt.op, tt.right, got, tt.want)
			}
		})
	}
}

func TestRunFormatsNumbers(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{1150, "1150"},
		{0.05, "0.05"},
		{1.0 / 3, "0.3333333333333333"},
		{123456789012, "123456789012"},
		{1e21, "1e+21"},
		{1e-7, "1e-07"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := run(t, bytecode.Program{
				Constants:    []float64{tt.value},
				Instructions: []bytecode.Instruction{{Op: bytecode.Const}, {Op: bytecode.Print}, {Op: bytecode.Halt}},
			}).Output
			if !slices.Equal(got, []string{tt.want}) {
				t.Errorf("output = %v, want %s", got, tt.want)
			}
		})
	}
}

func TestRunNegationHidesNegativeZero(t *testing.T) {
	got := run(t, bytecode.Program{
		Constants: []float64{0, 3},
		Instructions: []bytecode.Instruction{
			{Op: bytecode.Const, Operand: 0}, {Op: bytecode.Neg}, {Op: bytecode.Print},
			{Op: bytecode.Const, Operand: 1}, {Op: bytecode.Neg}, {Op: bytecode.Print},
			{Op: bytecode.Halt},
		},
	}).Output
	if want := []string{"0", "-3"}; !slices.Equal(got, want) {
		t.Errorf("output = %v, want %v", got, want)
	}
}

func TestRunLoop(t *testing.T) {
	// let i = 0; while (i < 3) { i = i + 1; print i; }
	got := run(t, bytecode.Program{
		Constants: []float64{0, 3, 1},
		Variables: []bytecode.Variable{{Name: "i", TopLevel: true}},
		Instructions: []bytecode.Instruction{
			{Op: bytecode.Const, Operand: 0},
			{Op: bytecode.Store, Operand: 0},
			{Op: bytecode.Load, Operand: 0},
			{Op: bytecode.Const, Operand: 1},
			{Op: bytecode.Less},
			{Op: bytecode.JumpIfFalse, Operand: 13},
			{Op: bytecode.Load, Operand: 0},
			{Op: bytecode.Const, Operand: 2},
			{Op: bytecode.Add},
			{Op: bytecode.Store, Operand: 0},
			{Op: bytecode.Load, Operand: 0},
			{Op: bytecode.Print},
			{Op: bytecode.Jump, Operand: 2},
			{Op: bytecode.Halt},
		},
	})

	if want := []string{"1", "2", "3"}; !slices.Equal(got.Output, want) {
		t.Errorf("output = %v, want %v", got.Output, want)
	}
	if want := []vm.Variable{{Name: "i", Value: 3}}; !slices.Equal(got.Variables, want) {
		t.Errorf("variables = %v, want %v", got.Variables, want)
	}
	if want := 2 + 3*11 + 4 + 1; got.Steps != want {
		t.Errorf("steps = %d, want %d", got.Steps, want)
	}
}

func TestRunReportsOnlyAssignedTopLevelVariables(t *testing.T) {
	got := run(t, bytecode.Program{
		Constants: []float64{1},
		Variables: []bytecode.Variable{
			{Name: "global", TopLevel: true}, {Name: "local"}, {Name: "unreached", TopLevel: true},
		},
		Instructions: []bytecode.Instruction{
			{Op: bytecode.Const}, {Op: bytecode.Store, Operand: 0},
			{Op: bytecode.Const}, {Op: bytecode.Store, Operand: 1},
			{Op: bytecode.Halt},
		},
	}).Variables
	if want := []vm.Variable{{Name: "global", Value: 1}}; !slices.Equal(got, want) {
		t.Errorf("variables = %v, want %v", got, want)
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name    string
		program bytecode.Program
		code    diag.Code
		message string
	}{
		{"division by zero", binary(bytecode.Div, 1, 0), diag.DivisionByZero, "division by zero"},
		{"overflow", binary(bytecode.Mul, 1e308, 10), diag.NumberOverflow, "result is too large"},
		{"negative overflow", binary(bytecode.Mul, -1e308, 10), diag.NumberOverflow, "result is too large"},
		{"infinite loop", bytecode.Program{
			Instructions: []bytecode.Instruction{{Op: bytecode.Jump, Operand: 0, Span: at}},
		}, diag.InstructionLimitExceeded, "program exceeded the limit of 100 instructions"},
		{"endless output", bytecode.Program{
			Constants: []float64{1},
			Instructions: []bytecode.Instruction{
				{Op: bytecode.Const}, {Op: bytecode.Print, Span: at}, {Op: bytecode.Jump, Operand: 0},
			},
		}, diag.OutputLimitExceeded, "program exceeded the limit of 5 printed values"},
		{"endless pushing", bytecode.Program{
			Constants:    []float64{1},
			Instructions: []bytecode.Instruction{{Op: bytecode.Const, Span: at}, {Op: bytecode.Jump, Operand: 0}},
		}, diag.StackOverflow, "program exceeded the limit of 4 values on the stack"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := vm.Run(tt.program, limits)

			var got *diag.Diagnostic
			if !errors.As(err, &got) {
				t.Fatalf("Run() error = %v, want a *diag.Diagnostic", err)
			}
			want := diag.Diagnostic{Phase: diag.Runtime, Code: tt.code, Message: tt.message, Span: at}
			if *got != want {
				t.Errorf("diagnostic = %+v, want %+v", *got, want)
			}
		})
	}
}

func TestRunKeepsOutputPrintedBeforeAnError(t *testing.T) {
	program := binary(bytecode.Div, 1, 0)
	program.Instructions = append([]bytecode.Instruction{{Op: bytecode.Const}, {Op: bytecode.Print}}, program.Instructions...)

	got, err := vm.Run(program, limits)
	if err == nil {
		t.Fatal("Run() error = nil, want division by zero")
	}
	if want := []string{"1"}; !slices.Equal(got.Output, want) {
		t.Errorf("output = %v, want %v", got.Output, want)
	}
}

func TestRunAllowsExactlyTheStepLimit(t *testing.T) {
	program := binary(bytecode.Add, 1, 2) // five instructions

	if _, err := vm.Run(program, vm.Limits{MaxSteps: 5, MaxOutput: 1, MaxStack: 2}); err != nil {
		t.Errorf("Run() with 5 steps: unexpected error %v", err)
	}
	if _, err := vm.Run(program, vm.Limits{MaxSteps: 4, MaxOutput: 1, MaxStack: 2}); err == nil {
		t.Error("Run() with 4 steps: error = nil, want the limit to be enforced")
	}
}

// binary prints "left op right". Only the operation is marked with at.
func binary(op bytecode.Op, left, right float64) bytecode.Program {
	return bytecode.Program{
		Constants: []float64{left, right},
		Instructions: []bytecode.Instruction{
			{Op: bytecode.Const, Operand: 0},
			{Op: bytecode.Const, Operand: 1},
			{Op: op, Span: at},
			{Op: bytecode.Print},
			{Op: bytecode.Halt},
		},
	}
}

func run(t *testing.T, program bytecode.Program) vm.Execution {
	t.Helper()
	execution, err := vm.Run(program, limits)
	if err != nil {
		t.Fatalf("Run() unexpected error: %v", err)
	}
	return execution
}
