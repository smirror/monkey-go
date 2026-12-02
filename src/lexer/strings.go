package lexer

import (
	"fmt"
	"monkey-go/src/token"
	"strings"
	"unicode/utf8"
)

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
	value, message := decodeString(content)
	if message != "" {
		return token.Token{Type: token.ILLEGAL, Literal: l.input[start:l.position], LexicalError: message}
	}
	return token.Token{Type: token.STRING, Literal: value}
}

var stringEscapes = map[byte]byte{
	'n': '\n', 't': '\t', 'r': '\r', '\\': '\\', '"': '"',
}

// The scanner has already consumed the closing quote, so every backslash
// has a following byte. Copy unescaped bytes verbatim, including UTF-8.
func decodeString(content string) (string, string) {
	if !strings.ContainsRune(content, '\\') {
		return content, ""
	}
	var value strings.Builder
	for i := 0; i < len(content); i++ {
		if content[i] != '\\' {
			value.WriteByte(content[i])
			continue
		}
		i++
		decoded, ok := stringEscapes[content[i]]
		if !ok {
			_, size := utf8.DecodeRuneInString(content[i:])
			return "", fmt.Sprintf("invalid string escape %q", content[i-1:i+size])
		}
		value.WriteByte(decoded)
	}
	return value.String(), ""
}
