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
	return t.Kind() == types.None || t.Kind() == types.Option ||
		t.Kind() == types.Result && t.Arguments()[1].Kind() != types.Never
}

// A function exit discharges every obligation. A loop edge only leaves
// bindings from the target iteration and nested scopes, including for
// labelled break/continue. Pick a stable binding for the diagnostic.
func (f *ownershipFlow) leave(at ast.Node, depth int, edge string) {
	if f.live == nil || len(f.result.Diagnostics) != 0 {
		return
	}
	if f.pending > depth {
		f.errorAt(at.Span(), "linear argument not delivered to callee before %s", edge)
		return
	}
	var first semantic.BindingID
	for id, level := range f.live {
		if level >= depth && f.linear(f.bindings[id]) && (first == 0 || id < first) {
			first = id
		}
	}
	if first != 0 {
		name := f.result.Analysis.Bindings[first].Symbol.Name
		span := at.Span()
		if _, root := at.(*ast.Program); root {
			span = f.result.Analysis.Bindings[first].Span
		}
		f.errorAt(span, "linear value %s not consumed or transferred before %s", name, edge)
	}
}

// Affine values may be forgotten at a join. A linear value absent on
// just one continuing path cannot safely be consumed or forgotten later.
func (f *ownershipFlow) checkJoin(at ast.Node, left, right liveOwners) {
	var first semantic.BindingID
	for _, pair := range [][2]liveOwners{{left, right}, {right, left}} {
		for id := range pair[0] {
			if _, present := pair[1][id]; !present && f.linear(f.bindings[id]) && (first == 0 || id < first) {
				first = id
			}
		}
	}
	if first != 0 {
		name := f.result.Analysis.Bindings[first].Symbol.Name
		f.errorAt(at.Span(), "linear value %s left unconsumed on one branch", name)
	}
}
