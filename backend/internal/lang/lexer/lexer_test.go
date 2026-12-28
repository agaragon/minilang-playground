package lexer_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/lexer"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/token"
)

func TestTokenizeKinds(t *testing.T) {
	tests := []struct {
		name string
		code string
		want []token.Kind
	}{
		{"empty code", "", []token.Kind{token.EOF}},
		{"only whitespace", " \t\r\n ", []token.Kind{token.EOF}},
		{"arithmetic", "+ - * / ( )", []token.Kind{
			token.Plus, token.Minus, token.Star, token.Slash, token.LeftParen, token.RightParen, token.EOF,
		}},
		{"comparisons", "< <= > >= == !=", []token.Kind{
			token.Less, token.LessEqual, token.Greater, token.GreaterEqual, token.EqualEqual, token.BangEqual, token.EOF,
		}},
		{"longest operator wins", "===", []token.Kind{token.EqualEqual, token.Assign, token.EOF}},
		{"no whitespace needed", "a<=b;", []token.Kind{
			token.Identifier, token.LessEqual, token.Identifier, token.Semicolon, token.EOF,
		}},
		{"let statement", "let x = 2;", []token.Kind{
			token.Let, token.Identifier, token.Assign, token.Number, token.Semicolon, token.EOF,
		}},
		{"while statement", "while (i < 3) { print i; }", []token.Kind{
			token.While, token.LeftParen, token.Identifier, token.Less, token.Number, token.RightParen,
			token.LeftBrace, token.Print, token.Identifier, token.Semicolon, token.RightBrace, token.EOF,
		}},
		{"keywords are case sensitive and match whole words", "Let letter print1 while_", []token.Kind{
			token.Identifier, token.Identifier, token.Identifier, token.Identifier, token.EOF,
		}},
		{"comment until end of line", "1 // @ é ignored\n2", []token.Kind{token.Number, token.Number, token.EOF}},
		{"comment at end of code", "1 // done", []token.Kind{token.Number, token.EOF}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []token.Kind
			for _, tok := range tokenize(t, tt.code) {
				got = append(got, tok.Kind)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("kinds = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTokenizeLexemes(t *testing.T) {
	want := []string{"let", "_rate2", "=", "0.05", ";", ""}

	var got []string
	for _, tok := range tokenize(t, "let _rate2 = 0.05;") {
		got = append(got, tok.Lexeme)
	}
	if !slices.Equal(got, want) {
		t.Errorf("lexemes = %q, want %q", got, want)
	}
}

func TestTokenizeSpans(t *testing.T) {
	tests := []struct {
		name string
		code string
		want []source.Span
	}{
		{"same line", "ab <= 10", []source.Span{
			span(1, 1, 1, 3), span(1, 4, 1, 6), span(1, 7, 1, 9), span(1, 9, 1, 9),
		}},
		{"across lines", "a\n  b\n", []source.Span{
			span(1, 1, 1, 2), span(2, 3, 2, 4), span(3, 1, 3, 1),
		}},
		{"windows line endings", "a\r\nb", []source.Span{
			span(1, 1, 1, 2), span(2, 1, 2, 2), span(2, 2, 2, 2),
		}},
		{"after a comment", "// olá\nb", []source.Span{span(2, 1, 2, 2), span(2, 2, 2, 2)}},
		{"end of code after a non-ASCII comment counts characters", "// é", []source.Span{span(1, 5, 1, 5)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []source.Span
			for _, tok := range tokenize(t, tt.code) {
				got = append(got, tok.Span)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("spans = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		name string
		code string
		want diag.Diagnostic
	}{
		{"unknown character", "let a = 1;\nlet b = @;", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.UnexpectedCharacter,
			Message: "unexpected character '@'", Span: span(2, 9, 2, 10),
		}},
		{"non-ASCII character is reported whole", "let é = 1;", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.UnexpectedCharacter,
			Message: "unexpected character 'é'", Span: span(1, 5, 1, 6),
		}},
		{"lone bang", "!a", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.UnexpectedCharacter,
			Message: "unexpected character '!'", Span: span(1, 1, 1, 2),
		}},
		{"number without leading digit", ".5", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.UnexpectedCharacter,
			Message: "unexpected character '.'", Span: span(1, 1, 1, 2),
		}},
		{"number without fraction digits", "x = 5.;", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.MalformedNumber,
			Message: `malformed number "5."`, Span: span(1, 5, 1, 7),
		}},
		{"number with two points", "1.2.3", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.MalformedNumber,
			Message: `malformed number "1.2.3"`, Span: span(1, 1, 1, 6),
		}},
		{"number glued to letters", "2abc", diag.Diagnostic{
			Phase: diag.Lexer, Code: diag.MalformedNumber,
			Message: `malformed number "2abc"`, Span: span(1, 1, 1, 5),
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.Tokenize(newSource(t, tt.code))

			var got *diag.Diagnostic
			if !errors.As(err, &got) {
				t.Fatalf("Tokenize() error = %v, want a *diag.Diagnostic", err)
			}
			if *got != tt.want {
				t.Errorf("diagnostic = %+v, want %+v", *got, tt.want)
			}
			if tokens != nil {
				t.Errorf("tokens = %v, want nil on error", tokens)
			}
		})
	}
}

// FuzzTokenize checks that any valid source yields either a diagnostic or a
// token list that ends in EOF.
func FuzzTokenize(f *testing.F) {
	for _, seed := range []string{"", "let a = 1.5;", "// é", "a<=b\r\n!=", "1.", "@"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, code string) {
		src, err := source.New(code)
		if err != nil {
			t.Skip()
		}

		tokens, err := lexer.Tokenize(src)
		if err != nil {
			var d *diag.Diagnostic
			if !errors.As(err, &d) {
				t.Fatalf("error %v is not a *diag.Diagnostic", err)
			}
			return
		}
		if len(tokens) == 0 || tokens[len(tokens)-1].Kind != token.EOF {
			t.Fatalf("tokens = %v, want a list ending in EOF", tokens)
		}
	})
}

func tokenize(t *testing.T, code string) []token.Token {
	t.Helper()
	tokens, err := lexer.Tokenize(newSource(t, code))
	if err != nil {
		t.Fatalf("Tokenize(%q) unexpected error: %v", code, err)
	}
	return tokens
}

func newSource(t *testing.T, code string) source.Source {
	t.Helper()
	src, err := source.New(code)
	if err != nil {
		t.Fatalf("source.New(%q) unexpected error: %v", code, err)
	}
	return src
}

func span(startLine, startColumn, endLine, endColumn int) source.Span {
	return source.Span{
		Start: source.Position{Line: startLine, Column: startColumn},
		End:   source.Position{Line: endLine, Column: endColumn},
	}
}
