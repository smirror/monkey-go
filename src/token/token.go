package token

type TokenType string

type Token struct {
	Type         TokenType
	Literal      string
	Span         Span
	LexicalError string // Optional diagnostic for ILLEGAL tokens.
	Incomplete   bool   // The token could be completed by extending the source.
}

const (
	ILLEGAL = "ILLEGAL"
	COMMENT = "COMMENT" // returned only by NextTokenWithComments
	EOF     = "EOF"

	// 演算子＋リテラル
	IDENT         = "IDENT"  // add, foobar, x, y, ...
	INT           = "INT"    // 1234567890
	FLOAT         = "FLOAT"  // 3.14, 1e3
	STRING        = "STRING" // Unicode
	INTERP_START  = "INTERP_START"
	INTERP_MIDDLE = "INTERP_MIDDLE"
	INTERP_END    = "INTERP_END"
	FORMAT_SPEC   = "FORMAT_SPEC"

	// 演算子
	ASSIGN     = "="
	PLUS       = "+"
	MINUS      = "-"
	BANG       = "!"
	ASTERISK   = "*"
	SLASH      = "/"
	MODULO     = "%"
	BIT_AND    = "&"
	BIT_XOR    = "^"
	COMPLEMENT = "~"
	SHL        = "<<"
	SHR        = ">>"

	PLUS_ASSIGN     = "+="
	MINUS_ASSIGN    = "-="
	ASTERISK_ASSIGN = "*="
	SLASH_ASSIGN    = "/="
	MODULO_ASSIGN   = "%="
	BIT_AND_ASSIGN  = "&="
	BIT_OR_ASSIGN   = "|="
	BIT_XOR_ASSIGN  = "^="
	SHL_ASSIGN      = "<<="
	SHR_ASSIGN      = ">>="

	LT  = "<"
	GT  = ">"
	LTE = "<="
	GTE = ">="

	EQ     = "=="
	NOT_EQ = "!="

	AND       = "&&"
	OR        = "||"
	PIPE      = "|"
	ARROW     = "->"
	FAT_ARROW = "=>"

	// デリミタ
	COMMA     = ","
	SEMICOLON = ";"
	COLON     = ":"
	DOT       = "."
	QUESTION  = "?"

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// キーワード
	FUNCTION = "FUNCTION"
	MACRO    = "MACRO"
	LET      = "LET"
	CONST    = "CONST"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	IF       = "IF"
	MATCH    = "MATCH"
	ELSE     = "ELSE"
	RETURN   = "RETURN"
	FOR      = "FOR"
	IN       = "IN"
	WHILE    = "WHILE"
	BREAK    = "BREAK"
	CONTINUE = "CONTINUE"
)

var keyword = map[string]TokenType{
	"fn":       FUNCTION,
	"macro":    MACRO,
	"let":      LET,
	"const":    CONST,
	"true":     TRUE,
	"false":    FALSE,
	"if":       IF,
	"match":    MATCH,
	"else":     ELSE,
	"return":   RETURN,
	"for":      FOR,
	"in":       IN,
	"while":    WHILE,
	"break":    BREAK,
	"continue": CONTINUE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keyword[ident]; ok {
		return tok
	}
	return IDENT
}

// CompoundOperator returns the value operator, or "" for any other token.
func CompoundOperator(op string) string {
	switch op {
	case PLUS_ASSIGN, MINUS_ASSIGN, ASTERISK_ASSIGN, SLASH_ASSIGN, MODULO_ASSIGN,
		BIT_AND_ASSIGN, BIT_OR_ASSIGN, BIT_XOR_ASSIGN, SHL_ASSIGN, SHR_ASSIGN:
		return op[:len(op)-1]
	}
	return ""
}

func IsAssignment(op string) bool { return op == ASSIGN || CompoundOperator(op) != "" }

func IsLogical(op string) bool { return op == AND || op == OR }

// IsStrictBinary reports whether an infix expression evaluates both sides as values.
func IsStrictBinary(op string) bool { return !IsLogical(op) && !IsAssignment(op) }

func IsBitwise(op string) bool {
	switch op {
	case BIT_AND, PIPE, BIT_XOR, SHL, SHR:
		return true
	default:
		return false
	}
}
