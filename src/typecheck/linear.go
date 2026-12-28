package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (o *ownershipCheck) linear(t *types.Type) bool {
	return o.families[t.NominalIdentity()] == "linear"
}

// Mirror propagation.go: an inactive Result error tag is not a return path.
func canPropagateFailure(t *types.Type) bool {
	switch t.Kind() {
	case types.None, types.Option:
		return true
	case types.Result:
		return t.Arguments()[1].Kind() != types.Never
	}
	return false
}

// A function exit discharges every obligation. A loop edge only leaves
// bindings from the target iteration and nested scopes, including for
// labelled break/continue.
func (f *ownershipFlow) leave(at ast.Node, depth int, edge string) {
	if f.stopped() {
		return
	}
	if f.pending > depth {
		f.errorAt(at.Span(), "linear argument not delivered to callee before %s", edge)
		return
	}
	first := f.firstUnconsumed(f.live, nil, depth)
	if first == 0 {
		return
	}
	binding := f.result.Analysis.Bindings[first]
	span := at.Span()
	if _, root := at.(*ast.Program); root {
		span = binding.Span
	}
	f.errorAt(span, "linear value %s not consumed or transferred before %s", binding.Symbol.Name, edge)
}

// Pick the earliest linear binding in scope, excluding obligations shared
// by both branches at a join. Binding IDs are assigned in declaration order.
func (f *ownershipFlow) firstUnconsumed(live, shared liveOwners, depth int) semantic.BindingID {
	var first semantic.BindingID
	for id, level := range live {
		if _, present := shared[id]; present || level < depth {
			continue
		}
		if f.linear(f.bindings[id]) {
			first = earlierBinding(first, id)
		}
	}
	return first
}

func earlierBinding(a, b semantic.BindingID) semantic.BindingID {
	if a == 0 || b == 0 {
		return max(a, b)
	}
	return min(a, b)
}

// Affine values may be forgotten at a join. A linear value absent on
// just one continuing path cannot safely be consumed or forgotten later.
func (f *ownershipFlow) checkJoin(at ast.Node, left, right liveOwners) {
	leftOnly := f.firstUnconsumed(left, right, 0)
	rightOnly := f.firstUnconsumed(right, left, 0)
	if first := earlierBinding(leftOnly, rightOnly); first != 0 {
		name := f.result.Analysis.Bindings[first].Symbol.Name
		f.errorAt(at.Span(), "linear value %s left unconsumed on one branch", name)
	}
}
