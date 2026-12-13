package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func dynamicTensor(t *types.Type) bool {
	if t.Kind()!=types.Tensor{return false}
	_,known:=t.SequenceRank()
	return !known
}

func sequenceLiteralElement(expected *types.Type,kind types.Kind)*types.Type {
	if dynamicTensor(expected){return expected.Arguments()[0]}
	return typeArgument(expected,kind,0)
}

// Widen only at an expression boundary where the interpreter can convert
// the physical representation. Element type remains invariant.
func(c *checker)coerceSequence(node ast.Expression,actual,expected *types.Type)*types.Type {
	if !dynamicTensor(expected){return actual}
	actual=c.solver.Resolve(actual)
	if _,known:=actual.SequenceRank();!known{return actual}
	if err:=c.solver.Unify(actual.Arguments()[0],expected.Arguments()[0]);err!=nil{return actual}
	if actual.Kind()!=types.Tensor{c.result.sequenceWidens[node]=true}
	return c.solver.Resolve(expected)
}

func(l interpreterLowering)lowerSequenceWiden(node ast.Node)*ast.SequenceWidenExpression {
	expr,ok:=node.(ast.Expression)
	if !ok||node==l.skipSequenceWiden||!l.result.sequenceWidens[expr]{return nil}
	inner:=l
	inner.skipSequenceWiden=node
	out:=&ast.SequenceWidenExpression{Value:ast.Rewrite(node,inner.node).(ast.Expression)}
	ast.SetSpan(out,node.Span())
	return out
}
