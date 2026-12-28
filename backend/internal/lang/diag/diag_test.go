package diag_test

import (
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

func TestDiagnosticError(t *testing.T) {
	d := &diag.Diagnostic{
		Phase:   diag.Lexer,
		Code:    diag.UnexpectedCharacter,
		Message: "unexpected character '@'",
		Span: source.Span{
			Start: source.Position{Line: 3, Column: 7},
			End:   source.Position{Line: 3, Column: 8},
		},
	}

	want := "lexer error at 3:7: unexpected character '@'"
	if got := d.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
