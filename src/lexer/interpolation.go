package lexer

import (
	"monkey-go/src/token"
	"strings"
)

// Saved outer fields stay immutable so parser checkpoints can copy a Lexer.
type interpolation struct {
	outer *interpolation
	depth int
}

func (l *Lexer) fieldBoundary() token.Token {
	switch l.r {
	case '(', '[', '{':
		l.field.depth++
	case ')', ']', '}':
		if l.field.depth > 0 {
			l.field.depth--
		} else if l.r == '}' {
			return l.interpolatedPart(false)
		}
	case ':':
		if l.field.depth == 0 {
			return l.formatSpec()
		}
	}
	return token.Token{}
}

func (l *Lexer) formatSpec() token.Token {
	l.readRune()
	start := l.position
	for !l.atEnd() && l.r != '}' {
		switch l.r {
		case '{', '"', '\n', '\r':
			return token.Token{Type: token.ILLEGAL, LexicalError: "expected } after interpolation format"}
		}
		l.readRune()
	}
	return token.Token{Type: token.FORMAT_SPEC, Literal: l.input[start:l.position]}
}

// Each part consumes its opening quote or closing brace and the next delimiter.
func (l *Lexer) interpolatedPart(first bool) token.Token {
	l.readRune()
	start := l.position
	for !l.atEnd() {
		switch l.r {
		case '"':
			return l.finishPart(start, first)
		case '{', '}':
			if l.peekRune() != l.r {
				return l.finishPart(start, first)
			}
			l.readRune()
		case '\\':
			l.readRune()
		}
		l.readRune()
	}
	return token.Token{Type: token.ILLEGAL, LexicalError: "unterminated interpolated string", Incomplete: true}
}

func (l *Lexer) finishPart(start int, first bool) token.Token {
	value, message := decodeString(l.input[start:l.position])
	delim := l.r
	l.readRune()
	if message != "" {
		return token.Token{Type: token.ILLEGAL, LexicalError: message}
	}
	if delim == '}' {
		if l.r == '"' {
			l.readRune()
		}
		return token.Token{Type: token.ILLEGAL, LexicalError: "unmatched } in interpolated string (use }})"}
	}
	value = strings.ReplaceAll(strings.ReplaceAll(value, "{{", "{"), "}}", "}")
	return token.Token{Type: l.partKind(delim, first), Literal: value}
}

func (l *Lexer) partKind(delim rune, first bool) token.TokenType {
	if delim == '"' {
		if first {
			return token.STRING
		}
		l.field = *l.field.outer
		return token.INTERP_END
	}
	if !first {
		return token.INTERP_MIDDLE
	}
	outer := l.field
	l.field = interpolation{outer: &outer}
	return token.INTERP_START
}
