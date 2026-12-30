package lexer

import (
	"monkey-go/src/token"
	"unicode/utf8"
)

type Lexer struct {
	input        string
	source       *token.Source
	position     int // UTF-8 byte offset of the current rune
	readPosition int // UTF-8 byte offset of the next rune
	r            rune
	current      token.Position
	next         token.Position
	field        interpolation
}

func New(input string) *Lexer {
	return NewWithFilename("", input)
}

// NewWithFilename associates diagnostics with a source name and text snapshot.
func NewWithFilename(filename, input string) *Lexer {
	l := &Lexer{
		input:  input,
		source: &token.Source{Name: filename, Text: input},
		next:   token.Position{Line: 1, Column: 1},
	}
	l.readRune()
	return l
}

func (l *Lexer) readRune() {
	previous := l.r
	l.position = l.readPosition
	l.current = l.next
	if l.atEnd() {
		l.r = 0
		return
	}
	var size int
	l.r, size = utf8.DecodeRuneInString(l.input[l.position:])
	l.readPosition += size
	l.next = advancePosition(l.current, l.r, previous, size)
}

func (l *Lexer) atEnd() bool {
	return l.position >= len(l.input)
}

// CRLF is one newline; a lone CR or LF is also a newline.
func advancePosition(pos token.Position, current, previous rune, size int) token.Position {
	pos.Offset += size
	if current == '\r' || current == '\n' {
		if current != '\n' || previous != '\r' {
			pos.Line++
		}
		pos.Column = 1
	} else {
		pos.Column++
	}
	return pos
}

var singleCharacterTokens = map[rune]token.TokenType{
	';': token.SEMICOLON, '?': token.QUESTION,
	':': token.COLON, ',': token.COMMA, '(': token.LPAREN, '.': token.DOT,
	')': token.RPAREN, '{': token.LBRACE, '}': token.RBRACE,
	'[': token.LBRACKET, ']': token.RBRACKET,
}

var operatorStart = map[rune]token.TokenType{
	'+': token.PLUS, '-': token.MINUS, '*': token.ASTERISK, '/': token.SLASH, '%': token.MODULO,
	'=': token.ASSIGN, '!': token.BANG, '<': token.LT, '>': token.GT,
	'&': token.BIT_AND, '|': token.PIPE, '^': token.BIT_XOR, '~': token.COMPLEMENT,
}

var operatorPair = map[string]token.TokenType{
	"+=": token.PLUS_ASSIGN, "-=": token.MINUS_ASSIGN, "*=": token.ASTERISK_ASSIGN,
	"/=": token.SLASH_ASSIGN, "%=": token.MODULO_ASSIGN, "=>": token.FAT_ARROW, "->": token.ARROW,
	"==": token.EQ, "!=": token.NOT_EQ, "<=": token.LTE, ">=": token.GTE,
	"&&": token.AND, "||": token.OR, "&=": token.BIT_AND_ASSIGN, "|=": token.BIT_OR_ASSIGN,
	"^=": token.BIT_XOR_ASSIGN, "<<": token.SHL, ">>": token.SHR,
}

func (l *Lexer) NextToken() token.Token {
	if invalid := l.skipIgnored(); invalid != nil {
		return *invalid
	}
	start := l.current
	var tok token.Token
	if l.field.outer != nil {
		tok = l.fieldBoundary()
	}
	if tok.Type == "" {
		tok = l.readToken()
	}
	tok.Span = token.Span{Source: l.source, Start: start, End: l.current}
	return tok
}

func (l *Lexer) skipIgnored() *token.Token {
	for {
		l.skipWhitespace()
		if !l.atComment() {
			return nil
		}
		if invalid := l.skipComment(); invalid != nil {
			return invalid
		}
	}
}

func (l *Lexer) atComment() bool {
	if l.r != '/' {
		return false
	}
	next := l.peekRune()
	return next == '/' || next == '*'
}

func (l *Lexer) skipComment() *token.Token {
	if l.peekRune() == '/' {
		l.skipLineComment()
		return nil
	}
	return l.skipBlockComment()
}

func (l *Lexer) readToken() token.Token {
	if l.atEnd() {
		return token.Token{Type: token.EOF, Incomplete: l.field.outer != nil}
	}
	if tok, ok := l.readOperator(); ok {
		return tok
	}
	if l.r == '"' {
		return l.readString()
	}
	if l.r == '`' {
		return l.readRawString()
	}
	if isLetter(l.r) {
		return l.readIdentifier()
	}
	if isDigit(l.r) {
		return l.readNumber()
	}
	kind, ok := singleCharacterTokens[l.r]
	if !ok {
		kind = token.ILLEGAL
	}
	tok := newToken(kind, l.r)
	l.readRune()
	return tok
}

func (l *Lexer) skipLineComment() {
	for !l.atEnd() && l.r != '\n' && l.r != '\r' {
		l.readRune()
	}
}

func (l *Lexer) skipWhitespace() {
	for l.r == ' ' || l.r == '\t' || l.r == '\n' || l.r == '\r' {
		l.readRune()
	}
}

func (l *Lexer) readIdentifier() token.Token {
	position := l.position
	for isLetter(l.r) || isDigit(l.r) {
		l.readRune()
	}
	literal := l.input[position:l.position]
	if literal == "f" && l.r == '"' {
		return l.interpolatedPart(true)
	}
	return token.Token{Type: token.LookupIdent(literal), Literal: literal}
}

func isLetter(r rune) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || r == '_'
}

func (l *Lexer) readNumber() token.Token {
	position := l.position
	kind := token.TokenType(token.INT)
	// Prefixed integers are one token, even if a digit is invalid for
	// the radix. The parser validates the complete spelling; do not
	// accidentally accept an invalid suffix as another expression.
	if l.r == '0' {
		switch l.peekRune() {
		case 'x', 'X', 'b', 'B', 'o', 'O':
			l.readRune()
			l.readRune()
			for isDigit(l.r) || isLetter(l.r) {
				l.readRune()
			}
			return token.Token{Type: kind, Literal: l.input[position:l.position]}
		}
	}
	l.readDigits()
	if l.r == '.' && isDigit(l.peekRune()) {
		kind = token.FLOAT
		l.readRune()
		l.readDigits()
	}
	if l.r == 'e' || l.r == 'E' {
		kind = token.FLOAT
		l.readRune()
		if l.r == '+' || l.r == '-' {
			l.readRune()
		}
		if !isDigit(l.r) {
			return token.Token{Type: token.ILLEGAL, Literal: l.input[position:l.position]}
		}
		l.readDigits()
	}
	return token.Token{Type: kind, Literal: l.input[position:l.position]}
}

func (l *Lexer) readDigits() {
	// Preserve separators in the original token and source span.
	// strconv validates placement (including in floating exponents).
	for isDigit(l.r) || l.r == '_' {
		l.readRune()
	}
}

func isDigit(r rune) bool {
	return '0' <= r && r <= '9'
}

func newToken(tokenType token.TokenType, r rune) token.Token {
	return token.Token{Type: tokenType, Literal: string(r)}
}

func (l *Lexer) peekRune() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.readPosition:])
	return r
}

func (l *Lexer) readOperator() (token.Token, bool) {
	kind, ok := operatorStart[l.r]
	if !ok {
		return token.Token{}, false
	}
	start := l.position
	l.readRune()
	if pair, ok := operatorPair[l.input[start:l.readPosition]]; ok {
		kind = pair
		l.readRune()
		shift := kind == token.SHL || kind == token.SHR
		if shift && l.r == '=' {
			l.readRune()
			kind = token.TokenType(l.input[start:l.position])
		}
	}
	return token.Token{Type: kind, Literal: l.input[start:l.position]}, true
}
