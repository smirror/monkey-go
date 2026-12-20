package parser

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"strings"
)

// Go's base-zero conversions also accept implicit octal. Check the spelling
// before converting either an integer expression or a Tensor rank.
func (p *Parser) integerText() string {
	text := p.curToken.Literal
	if len(text) < 2 || text[0] != '0' {
		return text
	}
	switch text[1] {
	case 'x', 'X', 'o', 'O', 'b', 'B':
		return text
	}
	digits := strings.TrimLeft(strings.ReplaceAll(text, "_", ""), "0")
	var hint string
	switch {
	case digits == "":
		hint = "Use '0'"
	case strings.ContainsAny(digits, "89"):
		hint = "Use '" + digits + "' for decimal"
	default:
		hint = "Use '0o" + digits + "' for octal or '" + digits + "' for decimal"
	}
	p.addError("leading zeros are not allowed in integer literals. "+hint, p.curToken)
	return "0" // Recover through the enclosing expression without cascading errors.
}

// Retain literal magnitudes above MaxInt64 until contextual type checking.
// No source integer magnitude may exceed 128 bits.
func parseWideInteger(tok token.Token) *ast.WideIntegerLiteral {
	text := tok.Literal
	// Limit significant digits before arbitrary-precision parsing, using
	// the same base-zero grammar as strconv.ParseInt. Keep the original
	// spelling for SetString so malformed separators are never normalized
	// into valid input.
	digits := strings.ReplaceAll(text, "_", "")
	limit := 39
	if len(digits) > 1 && digits[0] == '0' {
		switch digits[1] {
		case 'x', 'X':
			limit, digits = 32, digits[2:]
		case 'b', 'B':
			limit, digits = 128, digits[2:]
		case 'o', 'O':
			limit, digits = 43, digits[2:]
		}
	}
	digits = strings.TrimLeft(digits, "0")
	if len(digits) == 0 || len(digits) > limit {
		return nil
	}
	value, ok := new(big.Int).SetString(text, 0)
	if !ok || value.IsInt64() || value.Sign() < 0 || value.BitLen() > 128 {
		return nil
	}
	return &ast.WideIntegerLiteral{Token: tok, Magnitude: value.String()}
}
