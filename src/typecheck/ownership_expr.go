package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (f *ownershipFlow) expr(expr ast.Expression, use ownerUse) {
	if expr == nil || f.stopped() {
		return
	}
	t := f.nodes[expr]
	if !f.validUse(expr, t, use) {
		return
	}
	f.evaluate(expr, use)
	if t.Kind() == types.Never {
		f.live = nil
		return
	}
	if use == discard && !f.stopped() {
		f.checkDiscard(expr, t)
	}
}

func (o *ownershipCheck) validUse(expr ast.Expression, t *types.Type, use ownerUse) bool {
	needsCopy := use == ordinary || use == callee
	if needsCopy && o.owned(t) {
		o.errorAt(expr.Span(), "unsupported escape or copy of owned value %s", Display(t))
		return false
	}
	if use == callee || unquantified(t).Kind() != types.Function {
		return true
	}
	if _, literal := expr.(*ast.FunctionLiteral); !literal && o.containsOwner(t) {
		o.errorAt(expr.Span(), "ownership-bearing functions require direct calls")
		return false
	}
	return true
}

func (o *ownershipCheck) checkDiscard(expr ast.Expression, t *types.Type) {
	if o.linear(t) {
		o.errorAt(expr.Span(), "discarded linear value %s; consume it or transfer ownership", Display(t))
	}
}

func (f *ownershipFlow) evaluate(expr ast.Expression, use ownerUse) {
	switch n := expr.(type) {
	case *ast.Identifier:
		if f.owned(f.bindings[f.result.Analysis.References[n].Binding]) {
			f.move(n)
		}
	case *ast.IfExpression:
		f.conditional(n, use)
	case *ast.MatchExpression:
		f.match(n, use)
	case *ast.MacroExpansion:
		f.statements(n.Body.Statements, use)
	case *ast.CallExpression:
		f.call(n)
	default:
		f.operands(expr)
	}
}

func (f *ownershipFlow) operands(expr ast.Expression) {
	switch n := expr.(type) {
	case *ast.FieldExpression:
		f.field(n)
	case *ast.InfixExpression:
		f.infix(n)
	case *ast.PrefixExpression:
		f.expr(n.Right, ordinary)
	case *ast.PropagateExpression:
		f.propagate(n)
	case *ast.IndexExpression:
		f.index(n)
	case *ast.SliceExpression:
		f.slice(n)
	default:
		f.literalOperands(expr)
	}
}

func (f *ownershipFlow) propagate(n *ast.PropagateExpression) {
	f.expr(n.Operand, ordinary)
	if canPropagateFailure(f.nodes[n.Operand]) {
		f.leave(n, 0, "? failure return")
	}
}

// Extracting an ordinary field consumes the entire record. A bound
// method is not a field: it would retain a receiver in a closure.
func (f *ownershipFlow) field(n *ast.FieldExpression) {
	if _, _, field := f.nodes[n.Left].FieldIndex(n.Name.Literal); field {
		f.expr(n.Left, transfer)
		return
	}
	f.expr(n.Left, ordinary)
}

func (f *ownershipFlow) infix(n *ast.InfixExpression) {
	f.expr(n.Left, ordinary)
	switch rightEvaluation(n) {
	case rightRequired:
		f.expr(n.Right, ordinary)
	case rightConditional:
		f.optional(n.Right)
	}
}

// An unrestricted T is copyable in its definition, even when the instantiated
// signature appears to accept a handle. Demand an owned position in the
// original signature (e.g. Handle<S>), not just the specialized one.
func (f *ownershipFlow) call(n *ast.CallExpression) {
	fn := n.Function
	if index, ok := fn.(*ast.IndexExpression); ok && f.result.Analysis.TypeApplications[index] {
		fn = index.Left
	}
	params := f.sourceParameters(fn)
	f.expr(fn, callee)
	pending := f.pending
	modes := f.result.CallModes[n]
	for i, arg := range n.Arguments {
		if i < len(modes) && modes[i] != semantic.Eager {
			f.lazyArgument(arg)
			continue
		}
		f.eagerArgument(arg, contextualParameter(params, i))
	}
	f.pending = pending
}

func (o *ownershipCheck) sourceParameters(fn ast.Expression) []types.Parameter {
	var source *types.Type
	switch v := fn.(type) {
	case *ast.Identifier:
		source = o.bindings[o.result.Analysis.References[v].Binding]
	case *ast.FunctionLiteral:
		source = o.result.functionTemplates[v]
	}
	if signature := unquantified(source); signature.Kind() == types.Function {
		return signature.Parameters()
	}
	return nil
}

// A thunk can run zero or many times, in its own return scope.
func (o *ownershipCheck) lazyArgument(arg ast.Expression) {
	thunk := o.newFlow()
	thunk.expr(arg, ordinary)
	thunk.leave(arg, 0, "lazy argument")
}

func (f *ownershipFlow) eagerArgument(arg ast.Expression, param *types.Type) {
	use := ordinary
	if f.owned(param) {
		use = transfer
	}
	f.expr(arg, use)
	if f.linear(f.nodes[arg]) {
		// A return or ? in a later argument can bypass the callee.
		f.pending = f.depth + 1
	}
}

func (f *ownershipFlow) literalOperands(expr ast.Expression) {
	switch n := expr.(type) {
	case *ast.RecordLiteral:
		for _, field := range n.Fields {
			f.expr(field.Value, ordinary)
		}
	case *ast.ArrayLiteral:
		f.elements(n.Elements)
	case *ast.TupleLiteral:
		f.elements(n.Elements)
	case *ast.MatrixLiteral:
		f.elements(n.Elements)
	case *ast.HashMapLiteral:
		f.hashMap(n)
	}
}

func (f *ownershipFlow) hashMap(n *ast.HashMapLiteral) {
	for _, pair := range n.Pairs {
		f.expr(pair.Key, ordinary)
		f.expr(pair.Value, ordinary)
	}
}

func (f *ownershipFlow) elements(elements []ast.Expression) {
	for _, el := range elements {
		f.expr(el, ordinary)
	}
}

func (f *ownershipFlow) index(n *ast.IndexExpression) {
	f.expr(n.Left, ordinary)
	// An absent intermediate lookup skips later coordinates. A Tensor
	// rank mismatch can skip even the first coordinate.
	if f.nodes[n.Left].Kind() == types.Tensor {
		f.optional(n.Index)
	} else {
		f.expr(n.Index, ordinary)
	}
	for _, index := range n.AdditionalIndices {
		f.optional(index)
	}
}

func (f *ownershipFlow) slice(n *ast.SliceExpression) {
	f.expr(n.Left, ordinary)
	if !n.Indexed() {
		f.elements(n.Bounds())
		return
	}
	for _, bound := range n.Bounds() {
		f.optional(bound)
	}
}
