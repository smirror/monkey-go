package evaluator

import (
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// FixedLiteralValue is shared with the bounded constant evaluator; it
// materializes only a checked, already rounded literal, never user code.
func FixedLiteralValue(node *ast.FixedLiteral) object.Object {
	if types.Equal(node.Descriptor,types.F32) {
		return checkedFloat32(node.Float)
	}
	value,ok:=new(big.Int).SetString(node.Integer,10)
	if !ok {return newError("invalid checked integer literal")}
	return checkedFixedInteger(node.Descriptor,value)
}
