package lexer

import (
	"fmt"
	"monkey-go/src/token"
	"strconv"
	"strings"
	"unicode/utf8"
)

func (l *Lexer) readRawString() token.Token {
	start := l.position
	l.readRune()
	for !l.atEnd() && l.r != '`' {
		l.readRune()
	}
	if l.atEnd() {
		return token.Token{Type: token.ILLEGAL, Literal: l.input[start:], LexicalError: "unterminated raw string literal", Incomplete: true}
	}
	text := l.input[start+1 : l.position]
	l.readRune()
	return token.Token{Type: token.STRING, Literal: text}
}

func (l *Lexer) readString() token.Token {
	start := l.position
	l.readRune()
	for !l.atEnd() {
		switch l.r {
		case '"':
			return l.finishString(start)
		case '\\':
			// The escaped rune cannot terminate the string.
			l.readRune()
		}
		l.readRune()
	}
	return token.Token{
		Type:         token.ILLEGAL,
		Literal:      l.input[start:l.position],
		LexicalError: "unterminated string literal",
		Incomplete:   true,
	}
}

func (l *Lexer) finishString(start int) token.Token {
	content := l.input[start+1 : l.position]
	l.readRune()
	value, message := decodeString(content, false)
	if message != "" {
		return token.Token{Type: token.ILLEGAL, Literal: l.input[start:l.position], LexicalError: message}
	}
	return token.Token{Type: token.STRING, Literal: value}
}

var stringEscapes = map[byte]byte{
	'n': '\n', 't': '\t', 'r': '\r', '\\': '\\', '"': '"',
}

// Consume brace pairs and escapes in source order, never in decoded text.
func decodeString(content string, interpolated bool) (string, string) {
	if !interpolated && !strings.ContainsRune(content, '\\') {
		return content, ""
	}
	var value strings.Builder
	for i := 0; i < len(content); i++ {
		if interpolated && doubledBrace(content[i:]) {
			i++
		}
		if content[i] != '\\' {
			value.WriteByte(content[i])
			continue
		}
		n, message := writeEscape(&value, content[i+1:])
		if message != "" {
			return "", message
		}
		i += n
	}
	return value.String(), ""
}

// Return the number of input bytes consumed after the backslash. Never
// reinterpret decoded bytes as interpolation delimiters or further escapes.
func writeEscape(value *strings.Builder, input string) (int, string) {
	if input == "" {
		return 0, "incomplete string escape"
	}
	switch input[0] {
	case 'x':
		if len(input) < 3 {
			return 0, "invalid string escape: expected two hex digits after \\x"
		}
		b, err := strconv.ParseUint(input[1:3], 16, 8)
		if err != nil {
			return 0, "invalid string escape: expected two hex digits after \\x"
		}
		value.WriteByte(byte(b))
		return 3, ""
	case 'u':
		return writeScalar(value, input)
	}
	if decoded, ok := stringEscapes[input[0]]; ok {
		value.WriteByte(decoded)
		return 1, ""
	}
	_, size := utf8.DecodeRuneInString(input)
	return 0, fmt.Sprintf("invalid string escape %q", "\\"+input[:size])
}

func writeScalar(value *strings.Builder, input string) (int, string) {
	end := strings.IndexByte(input, '}')
	if !strings.HasPrefix(input, "u{") || end < 3 {
		return 0, `invalid string escape: expected \u{1 to 6 hex digits}`
	}
	if end > 8 {
		return 0, "Unicode escape requires at most six hex digits"
	}
	scalar, err := strconv.ParseUint(input[2:end], 16, 21)
	if err != nil || scalar > utf8.MaxRune {
		return 0, "invalid Unicode scalar in string escape"
	}
	if !utf8.ValidRune(rune(scalar)) {
		return 0, "invalid Unicode scalar in string escape"
	}
	value.WriteRune(rune(scalar))
	return end + 1, ""
}

func doubledBrace(s string) bool {
	return strings.HasPrefix(s, "{{") || strings.HasPrefix(s, "}}")
}
