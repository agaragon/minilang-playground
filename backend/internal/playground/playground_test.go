package playground_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/vm"
	"github.com/agaragon/minilang-playground/backend/internal/playground"
)

func TestRunPrograms(t *testing.T) {
	tests := []struct {
		name string
		code string
		want []string
	}{
		{"empty", "", nil},
		{"challenge example", "let a = 10;\nlet b = (a + 5) * 2;\nprint b;", []string{"30"}},
		{"precedence", "print 2 + 3 * 4; print (2 + 3) * 4;", []string{"14", "20"}},
		{"associativity", "print 10 - 3 - 2; print 8 / 4 / 2;", []string{"5", "1"}},
		{"simple interest", "let p = 1000; print p + p * (5 / 100) * 3;", []string{"1150"}},
		{"sum with while", "let i = 1; let t = 0; while (i <= 5) { t = t + i; i = i + 1; } print t;", []string{"15"}},
		{"inner scope hides the outer variable",
			"let x = 1; let i = 0; while (i < 1) { let x = 2; print x; i = i + 1; } print x;", []string{"2", "1"}},
		{"block variable is new on each iteration",
			"let i = 0; while (i < 2) { let n = 0; n = n + 1; print n; i = i + 1; }", []string{"1", "1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := run(t, tt.code)
			if result.Diagnostic != nil {
				t.Fatalf("unexpected diagnostic: %v", result.Diagnostic)
			}
			if got := result.Execution.Output; !slices.Equal(got, tt.want) {
				t.Errorf("output = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunKeepsResultsUpToTheFailingPhase(t *testing.T) {
	tests := []struct {
		phase                                diag.Phase
		code                                 string
		tokens, program, bytecode, execution bool
	}{
		{diag.Lexer, "@", false, false, false, false},
		{diag.Parser, "let x = ;", true, false, false, false},
		{diag.Compiler, "print x;", true, true, false, false},
		{diag.Runtime, "print 1 / 0;", true, true, true, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.phase), func(t *testing.T) {
			result := run(t, tt.code)
			if result.Diagnostic == nil || result.Diagnostic.Phase != tt.phase {
				t.Fatalf("diagnostic = %v, want one from the %s", result.Diagnostic, tt.phase)
			}

			got := []bool{result.Tokens != nil, result.Program != nil, result.Bytecode != nil, result.Execution != nil}
			want := []bool{tt.tokens, tt.program, tt.bytecode, tt.execution}
			if !slices.Equal(got, want) {
				t.Errorf("present results = %v, want %v", got, want)
			}
		})
	}
}

func TestRunRejectsInvalidSource(t *testing.T) {
	service := playground.NewService(playground.DefaultLimits)
	if _, err := service.Run(strings.Repeat("a", source.MaxBytes+1)); !errors.Is(err, source.ErrTooLarge) {
		t.Errorf("error = %v, want %v", err, source.ErrTooLarge)
	}
}

func TestRunStopsInfiniteLoop(t *testing.T) {
	result := run(t, "while (1 == 1) {}")
	if result.Diagnostic == nil || result.Diagnostic.Code != diag.InstructionLimitExceeded {
		t.Errorf("diagnostic = %v, want %s", result.Diagnostic, diag.InstructionLimitExceeded)
	}
}

func TestDefaultStackLimitFitsTheDeepestExpression(t *testing.T) {
	const levels = 100
	code := "print " + strings.Repeat("1 + 1 * (", levels) + "1 + 1 * 1" + strings.Repeat(")", levels) + ";"

	if result := run(t, code); result.Diagnostic != nil {
		t.Errorf("unexpected diagnostic: %v", result.Diagnostic)
	}
}

// FuzzRun checks that no accepted source crashes any phase.
func FuzzRun(f *testing.F) {
	for _, seed := range []string{
		"let a = 10; print (a + 5) * -2;",
		"let i = 0; while (i < 3) { let x = i / 2; print x; i = i + 1; }",
		"print 1 / 0;", "print x;", "let x = ;", "@",
	} {
		f.Add(seed)
	}

	service := playground.NewService(vm.Limits{MaxSteps: 1_000, MaxOutput: 10, MaxStack: 256})
	f.Fuzz(func(t *testing.T, code string) {
		result, err := service.Run(code)
		if err != nil {
			t.Skip()
		}
		if result.Diagnostic == nil && result.Execution == nil {
			t.Fatal("result has neither a diagnostic nor an execution")
		}
	})
}

func run(t *testing.T, code string) playground.Result {
	t.Helper()
	result, err := playground.NewService(playground.DefaultLimits).Run(code)
	if err != nil {
		t.Fatalf("Run(%q) unexpected error: %v", code, err)
	}
	return result
}
