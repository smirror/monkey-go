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

// Widen at an expression boundary where lowering can convert the physical
// representation. Do not make mutable containers covariant.
func(c *checker)coerceSequence(node ast.Expression,actual,expected *types.Type)*types.Type {
	actual=c.solver.Resolve(actual)
	expected=c.solver.Resolve(expected)
	if types.Equal(actual,expected){return actual}
	// Unify is transactional; use an independent solver value so a failed
	// alternative cannot leak partial element constraints.
	trial:=c.solver
	target:=sequenceWidenTarget(&trial,actual,expected)
	if target==nil{return actual}
	c.solver=trial
	target=c.solver.Resolve(target)
	c.result.dynamicCoercions[node]=dynamicCoercion{source:c.solver.Resolve(actual),target:target}
	return target
}

// A union context may select a single representation-changing alternative.
// Prefer an existing assignable alternative, and never choose arbitrarily
// between two conversions. The selected target is lowered before the
// ordinary union assignment, so no runtime union dispatch is required.
func sequenceWidenTarget(solver *types.Solver,actual,expected *types.Type)*types.Type {
	if expected.Kind()==types.Union{return unionSequenceTarget(solver,actual,expected)}
	if sequenceWidenCompatible(solver,actual,expected){return expected}
	return nil
}

func unionSequenceTarget(solver *types.Solver,actual,expected *types.Type)*types.Type {
	if types.AssignableAbstract(actual,expected){return nil}
	var target *types.Type
	var selected types.Solver
	for _,member:=range expected.Arguments(){
		trial:=*solver
		if !sequenceWidenCompatible(&trial,actual,member){continue}
		if target!=nil{return nil}
		target,selected=member,trial
	}
	if target!=nil{*solver=selected}
	return target
}

func sequenceWidenCompatible(solver *types.Solver,actual,expected *types.Type)bool {
	if dynamicTensor(expected){return sequenceElementsMatch(solver,actual,expected)}
	if actual.Kind()!=expected.Kind(){return false}
	switch expected.Kind(){
	case types.Option,types.Result:
		return taggedSequenceWidenCompatible(solver,actual,expected)
	default:return false
	}
}

func sequenceElementsMatch(solver *types.Solver,actual,expected *types.Type)bool {
	if actual.Kind()==types.Union{
		for _,member:=range actual.Arguments(){
			if !sequenceElementsMatch(solver,member,expected){return false}
		}
		return true
	}
	if _,known:=actual.SequenceRank();!known && !dynamicTensor(actual){return false}
	return solver.Unify(actual.Arguments()[0],expected.Arguments()[0])==nil
}

// All unchanged payloads must already be assignable, and at least one
// payload must require rank widening. This avoids intercepting unrelated
// existing Option/Result conversions.
func taggedSequenceWidenCompatible(solver *types.Solver,actual,expected *types.Type)bool {
	changed:=false
	for i,source:=range actual.Arguments(){
		target:=expected.Arguments()[i]
		if types.AssignableAbstract(source,target){continue}
		if !sequenceWidenCompatible(solver,source,target){return false}
		changed=true
	}
	return changed
}
