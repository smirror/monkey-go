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
	text:=tok.Literal
	base,limit:=10,39
	if strings.HasPrefix(text,"0") {
		base,limit=8,43
	}
	digits:=strings.TrimLeft(text,"0")
	if len(digits)==0 || len(digits)>limit {
		return nil
	}
	value,ok:=new(big.Int).SetString(digits,base)
	if !ok || value.IsInt64() || value.Sign()<0 || value.BitLen()>128 {
		return nil
	}
	return &ast.WideIntegerLiteral{Token:tok,Magnitude:value.String()}
}
