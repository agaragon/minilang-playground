// Package lexer turns source code into tokens.
package lexer

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/token"
)

var keywords = map[string]token.Kind{
	"let":   token.Let,
	"print": token.Print,
	"while": token.While,
}

var operators = map[string]token.Kind{
	"+":  token.Plus,
	"-":  token.Minus,
	"*":  token.Star,
	"/":  token.Slash,
	"=":  token.Assign,
	"==": token.EqualEqual,
	"!=": token.BangEqual,
	"<":  token.Less,
	"<=": token.LessEqual,
	">":  token.Greater,
	">=": token.GreaterEqual,
	"(":  token.LeftParen,
	")":  token.RightParen,
	"{":  token.LeftBrace,
	"}":  token.RightBrace,
	";":  token.Semicolon,
}

// Tokenize splits src into tokens, always ending with an EOF token. It stops
// at the first error, which is a *diag.Diagnostic.
func Tokenize(src source.Source) ([]token.Token, error) {
	s := &scanner{rest: src.Text(), pos: source.Position{Line: 1, Column: 1}}

	var tokens []token.Token
	for {
		tok, err := s.next()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Kind == token.EOF {
			return tokens, nil
		}
	}
}

// scanner holds the text still to be read and the position where it starts.
type scanner struct {
	rest string
	pos  source.Position
}

func (s *scanner) next() (token.Token, error) {
	s.skipIgnored()

	switch {
	case s.rest == "":
		return s.take(token.EOF, 0), nil
	case isDigit(s.rest[0]):
		return s.number()
	case isLetter(s.rest[0]):
		return s.word(), nil
	default:
		return s.operator()
	}
}

// skipIgnored advances past whitespace and line comments.
func (s *scanner) skipIgnored() {
	for {
		switch {
		case s.rest != "" && isSpace(s.rest[0]):
			s.advance(1)
		case strings.HasPrefix(s.rest, "//"):
			s.advance(prefixLen(s.rest, func(c byte) bool { return c != '\n' }))
		default:
			return
		}
	}
}

// number reads the whole run of characters that looks like a number, so that
// "1.2.3" and "2abc" are reported as one malformed number.
func (s *scanner) number() (token.Token, error) {
	n := prefixLen(s.rest, func(c byte) bool { return isWordPart(c) || c == '.' })

	if lexeme := s.rest[:n]; !isNumber(lexeme) {
		return token.Token{}, s.fail(diag.MalformedNumber, n, fmt.Sprintf("malformed number %q", lexeme))
	}
	return s.take(token.Number, n), nil
}

func (s *scanner) word() token.Token {
	n := prefixLen(s.rest, isWordPart)

	if kind, ok := keywords[s.rest[:n]]; ok {
		return s.take(kind, n)
	}
	return s.take(token.Identifier, n)
}

// operator tries two characters before one, so that "<=" is not read as "<".
func (s *scanner) operator() (token.Token, error) {
	for _, n := range []int{2, 1} {
		if len(s.rest) < n {
			continue
		}
		if kind, ok := operators[s.rest[:n]]; ok {
			return s.take(kind, n), nil
		}
	}

	r, size := utf8.DecodeRuneInString(s.rest)
	return token.Token{}, s.fail(diag.UnexpectedCharacter, size, fmt.Sprintf("unexpected character %q", r))
}

// take consumes n bytes and returns them as a token.
func (s *scanner) take(kind token.Kind, n int) token.Token {
	lexeme := s.rest[:n]
	return token.Token{Kind: kind, Lexeme: lexeme, Span: s.advance(n)}
}

// fail consumes n bytes and returns a diagnostic that points at them.
func (s *scanner) fail(code diag.Code, n int, message string) error {
	return &diag.Diagnostic{Phase: diag.Lexer, Code: code, Message: message, Span: s.advance(n)}
}

// advance consumes n bytes and returns the span they covered.
func (s *scanner) advance(n int) source.Span {
	start := s.pos
	for _, r := range s.rest[:n] {
		if r == '\n' {
			s.pos.Line++
			s.pos.Column = 1
		} else {
			s.pos.Column++
		}
	}
	s.rest = s.rest[n:]
	return source.Span{Start: start, End: s.pos}
}

// prefixLen returns how many leading bytes of text satisfy accept.
func prefixLen(text string, accept func(byte) bool) int {
	n := 0
	for n < len(text) && accept(text[n]) {
		n++
	}
	return n
}

// isNumber reports whether text is digits, optionally followed by a point and
// more digits.
func isNumber(text string) bool {
	whole, fraction, hasPoint := strings.Cut(text, ".")
	return isDigits(whole) && (!hasPoint || isDigits(fraction))
}

func isDigits(text string) bool {
	return text != "" && prefixLen(text, isDigit) == len(text)
}

func isSpace(c byte) bool    { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
func isDigit(c byte) bool    { return c >= '0' && c <= '9' }
func isLetter(c byte) bool   { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }
func isWordPart(c byte) bool { return isLetter(c) || isDigit(c) }
