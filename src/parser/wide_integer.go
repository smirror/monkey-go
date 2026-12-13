package parser

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"strings"
)

// Retain literal magnitudes above MaxInt64 until contextual type checking.
// The existing base-zero spelling is preserved, including leading-zero
// octal. No source integer magnitude may exceed 128 bits.
func parseWideInteger(tok token.Token) *ast.WideIntegerLiteral {
	text := tok.Literal
	// Limit significant digits before arbitrary-precision parsing, using
	// the same base-zero grammar as strconv.ParseInt. Keep the original
	// spelling for SetString so malformed separators are never normalized
	// into valid input.
	digits := strings.ReplaceAll(text, "_", "")
	limit := 39
	if len(digits) > 0 && digits[0] == '0' {
		limit = 43 // legacy leading-zero octal
		if len(digits) > 1 {
			switch digits[1] {
			case 'x', 'X':
				limit, digits = 32, digits[2:]
			case 'b', 'B':
				limit, digits = 128, digits[2:]
			case 'o', 'O':
				limit, digits = 43, digits[2:]
			}
		}
	}
	digits = strings.TrimLeft(digits, "0")
	if len(digits) == 0 || len(digits) > limit {
		return nil
	}
	value,ok:=new(big.Int).SetString(text,0)
	if !ok || value.IsInt64() || value.Sign()<0 || value.BitLen()>128 {
		return nil
	}
	return &ast.WideIntegerLiteral{Token:tok,Magnitude:value.String()}
}
