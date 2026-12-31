package ast

import "monkey-go/src/types"

// DynamicExpression is emitted only by checked lowering for a representation
// conversion: dynamic-interface packing or sequence rank widening.
type DynamicExpression struct {
	SourceLocation
	Value  Expression
	Source *types.Type // closed by specialization before packing erased builtins
	Target *types.Type
}

func (d *DynamicExpression) expressionNode()      {}
func (d *DynamicExpression) TokenLiteral() string { return d.Value.TokenLiteral() }
func (d *DynamicExpression) String() string       { return d.Value.String() }
