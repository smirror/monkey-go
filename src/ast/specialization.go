package ast

import "monkey-go/src/types"

// SpecializedExpression is emitted only by checked lowering when a
// quantified callable is used as a monomorphic first-class value.
type SpecializedExpression struct {
	SourceLocation
	Value     Expression
	Signature *types.Type
	Owner     *types.Type // selected independently when absent from Signature
}

func (s *SpecializedExpression) expressionNode()      {}
func (s *SpecializedExpression) TokenLiteral() string { return s.Value.TokenLiteral() }
func (s *SpecializedExpression) String() string       { return s.Value.String() }
