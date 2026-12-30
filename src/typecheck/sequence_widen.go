package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func dynamicTensor(t *types.Type) bool {
	if t.Kind() != types.Tensor {
		return false
	}
	_, known := t.SequenceRank()
	return !known
}

func sequenceLiteralElement(expected *types.Type, kind types.Kind) *types.Type {
	if dynamicTensor(expected) {
		return expected.Arguments()[0]
	}
	return typeArgument(expected, kind, 0)
}

// Widen at an expression boundary where lowering can convert the physical
// representation. Do not make mutable containers covariant.
func (c *checker) coerceSequence(node ast.Expression, actual, expected *types.Type) *types.Type {
	actual = c.solver.Resolve(actual)
	expected = c.solver.Resolve(expected)
	if types.Equal(actual, expected) {
		return actual
	}
	// Unify is transactional; use an independent solver value so a failed
	// alternative cannot leak partial element constraints.
	trial := c.solver
	target, ambiguous := sequenceWidenTarget(&trial, actual, expected)
	if ambiguous {
		c.errorAt(node.Span(), "cannot assign %s to %s: ambiguous Tensor widening, specify one union member with a type annotation", Display(actual), Display(expected))
		return nil
	}
	if target == nil {
		return actual
	}
	c.solver = trial
	target = c.solver.Resolve(target)
	c.result.dynamicCoercions[node] = dynamicCoercion{source: c.solver.Resolve(actual), target: target}
	return target
}

// A union context may select a single representation-changing alternative.
// Prefer an existing assignable alternative, and never choose arbitrarily
// between two conversions. The selected target is lowered before the
// ordinary union assignment, so no runtime union dispatch is required.
func sequenceWidenTarget(solver *types.Solver, actual, expected *types.Type) (target *types.Type, ambiguous bool) {
	if expected.Kind() != types.Union {
		if sequenceWidenCompatible(solver, actual, expected) {
			return expected, false
		}
		return nil, false
	}
	if types.AssignableAbstract(actual, expected) {
		return nil, false
	}
	var selected types.Solver
	for _, member := range expected.Arguments() {
		trial := *solver
		if !sequenceWidenCompatible(&trial, actual, member) {
			continue
		}
		if target != nil {
			return nil, true
		}
		target, selected = member, trial
	}
	if target != nil {
		*solver = selected
	}
	return target, false
}

func sequenceWidenCompatible(solver *types.Solver, actual, expected *types.Type) bool {
	if dynamicTensor(expected) {
		return sequenceElementsMatch(solver, actual, expected)
	}
	if actual.Kind() != expected.Kind() {
		return false
	}
	switch expected.Kind() {
	case types.Option, types.Result:
		return taggedSequenceWidenCompatible(solver, actual, expected)
	default:
		return false
	}
}

func sequenceElementsMatch(solver *types.Solver, actual, expected *types.Type) bool {
	if actual.Kind() == types.Union {
		for _, member := range actual.Arguments() {
			if !sequenceElementsMatch(solver, member, expected) {
				return false
			}
		}
		return true
	}
	if _, known := actual.SequenceRank(); !known && !dynamicTensor(actual) {
		return false
	}
	return solver.Unify(actual.Arguments()[0], expected.Arguments()[0]) == nil
}

// All unchanged payloads must already be assignable, and at least one
// payload must require rank widening. This avoids intercepting unrelated
// existing Option/Result conversions.
func taggedSequenceWidenCompatible(solver *types.Solver, actual, expected *types.Type) bool {
	changed := false
	for i, source := range actual.Arguments() {
		target := expected.Arguments()[i]
		if types.AssignableAbstract(source, target) {
			continue
		}
		if !sequenceWidenCompatible(solver, source, target) {
			return false
		}
		changed = true
	}
	return changed
}

// SequenceCoercion is the physical rank widening selected before lowering.
func (r *Result) SequenceCoercion(expr ast.Expression) (source, target *types.Type) {
	if !canLower(r) {
		return nil, nil
	}
	p := r.dynamicCoercions[expr]
	if p.target.Kind() == types.Dynamic {
		return nil, nil
	}
	return p.source, p.target
}
