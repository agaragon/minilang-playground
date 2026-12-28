// Package token defines the vocabulary shared by the lexer and the parser.
package token

import "github.com/agaragon/minilang-playground/backend/internal/lang/source"

// Kind classifies a token.
type Kind string

const (
	EOF        Kind = "EOF"
	Number     Kind = "NUMBER"
	Identifier Kind = "IDENTIFIER"

	Let   Kind = "LET"
	Print Kind = "PRINT"
	While Kind = "WHILE"

	Plus  Kind = "PLUS"
	Minus Kind = "MINUS"
	Star  Kind = "STAR"
	Slash Kind = "SLASH"

	Assign       Kind = "ASSIGN"
	EqualEqual   Kind = "EQUAL_EQUAL"
	BangEqual    Kind = "BANG_EQUAL"
	Less         Kind = "LESS"
	LessEqual    Kind = "LESS_EQUAL"
	Greater      Kind = "GREATER"
	GreaterEqual Kind = "GREATER_EQUAL"

	LeftParen  Kind = "LEFT_PAREN"
	RightParen Kind = "RIGHT_PAREN"
	LeftBrace  Kind = "LEFT_BRACE"
	RightBrace Kind = "RIGHT_BRACE"
	Semicolon  Kind = "SEMICOLON"
)

// Token is a classified piece of source code.
type Token struct {
	Kind   Kind
	Lexeme string
	Span   source.Span
}
