package ast

// SequenceWidenExpression converts a fixed-rank collection to a dynamic
// Tensor. It is emitted only by checked lowering.
type SequenceWidenExpression struct {
	SourceLocation
	Value Expression
}
func(d *SequenceWidenExpression)expressionNode(){}
func(d *SequenceWidenExpression)TokenLiteral()string{return d.Value.TokenLiteral()}
func(d *SequenceWidenExpression)String()string{return d.Value.String()}
