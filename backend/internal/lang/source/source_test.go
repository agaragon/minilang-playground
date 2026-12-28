package source_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr error
	}{
		{"accepts regular code", "let a = 10;", nil},
		{"accepts empty code", "", nil},
		{"accepts code at the size limit", strings.Repeat("a", source.MaxBytes), nil},
		{"rejects code over the size limit", strings.Repeat("a", source.MaxBytes+1), source.ErrTooLarge},
		{"measures the limit in bytes, not characters", strings.Repeat("é", source.MaxBytes/2+1), source.ErrTooLarge},
		{"rejects invalid UTF-8", "let a = \xff;", source.ErrInvalidUTF8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := source.New(tt.text)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && src.Text() != tt.text {
				t.Errorf("Text() = %q, want %q", src.Text(), tt.text)
			}
		})
	}
}
