package ast

import "monkey-go/src/types"

// DynamicExpression is emitted only by checked lowering.
type DynamicExpression struct {
	SourceLocation
	Value Expression
	Target *types.Type
}
func (d *DynamicExpression) expressionNode(){}
func (d *DynamicExpression) TokenLiteral() string{return d.Value.TokenLiteral()}
func (d *DynamicExpression) String() string{return d.Value.String()}
