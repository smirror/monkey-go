package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

type ownerUse uint8

const (
	ordinary ownerUse = iota // a copyable value is required
	discard
	transfer // binding, direct parameter, result or consuming projection
	callee
)

// nil denotes a path with no normal successor. A binding can be moved only
// where it is live on every incoming path and outside any repeating context
// entered since its creation. A loop-local binding is fresh each iteration.
type liveOwners map[semantic.BindingID]int

type ownershipFlow struct {
	*ownershipCheck
	live  liveOwners
	depth int
}

func (o *ownershipCheck) newFlow() *ownershipFlow {
	return &ownershipFlow{ownershipCheck: o, live: make(liveOwners)}
}

func (f *ownershipFlow) bindOwner(name *ast.Identifier) {
	id := f.binding(name)
	if f.live == nil || !f.owned(f.bindings[id]) {
		return
	}
	b := f.result.Analysis.Bindings[id]
	if b.Mutable || b.ByName {
		f.errorAt(name.Span(), "owned binding %s must be immutable and eager", name.Value)
	}
	f.live[id] = f.depth
}

func (f *ownershipFlow) move(name *ast.Identifier) {
	id := f.result.Analysis.References[name].Binding
	depth, ok := f.live[id]
	switch {
	case !ok:
		f.errorAt(name.Span(), "owned value %s already moved or captured from another scope", name.Value)
	case depth != f.depth:
		f.errorAt(name.Span(), "cannot move outer owned value %s in a loop or guard", name.Value)
	default:
		delete(f.live, id)
	}
}

func mergeOwners(a, b liveOwners) liveOwners {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	for id := range a {
		if _, ok := b[id]; !ok {
			delete(a, id)
		}
	}
	return a
}

func (f *ownershipFlow) statements(stmts []ast.Statement, tail ownerUse) {
	for i, stmt := range stmts {
		if f.live == nil || len(f.result.Diagnostics) != 0 {
			return
		}
		use := discard
		if i == len(stmts)-1 {
			use = tail
		}
		switch n := stmt.(type) {
		case *ast.ExpressionStatement:
			f.expr(n.Expression, use)
		case *ast.LetStatement:
			if n.Constant {
				f.rejectStorage(n.Name)
			}
			f.expr(n.Value, transfer)
			f.bindOwner(n.Name)
			// A let itself yields its initializer. Do not publish a second
			// reference via a block result while leaving the binding live.
			if use != discard && f.owned(f.nodes[n]) {
				f.errorAt(n.Span(), "return an owned binding explicitly, not a trailing let")
			}
		case *ast.DestructureStatement:
			f.expr(n.Value, ordinary)
		case *ast.ReturnStatement:
			f.expr(n.ReturnValue, transfer)
			f.live = nil
		case *ast.BlockStatement:
			f.statements(n.Statements, use)
		case *ast.ForInStatement:
			f.expr(n.Iterable, ordinary)
			f.loop(nil, n.Body)
		case *ast.WhileStatement:
			f.loop(n.Condition, n.Body)
		case *ast.BreakStatement, *ast.ContinueStatement:
			f.live = nil
		}
	}
}

func (f *ownershipFlow) loop(condition ast.Expression, body *ast.BlockStatement) {
	entry := f.live
	f.live = maps.Clone(entry)
	f.depth++
	f.expr(condition, ordinary)
	f.statements(body.Statements, discard)
	f.depth--
	// Zero iterations are possible; the body cannot move any outer value.
	f.live = entry
}

func (f *ownershipFlow) expr(expr ast.Expression, use ownerUse) {
	if expr == nil || f.live == nil || len(f.result.Diagnostics) != 0 {
		return
	}
	t := f.nodes[expr]
	if f.owned(t) && (use == ordinary || use == callee) {
		f.errorAt(expr.Span(), "unsupported escape or copy of owned value %s", Display(t))
		return
	}
	if t.Kind() == types.Function || t.Kind() == types.Quantified {
		_, literal := expr.(*ast.FunctionLiteral)
		if !literal && use != callee && f.containsOwner(t) {
			f.errorAt(expr.Span(), "ownership-bearing functions require direct calls")
			return
		}
	}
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
	case *ast.FieldExpression:
		// Extracting an ordinary field consumes the entire record. A bound
		// method is not a field: it would retain a receiver in a closure.
		left := f.nodes[n.Left]
		if _, _, field := left.FieldIndex(n.Name.Literal); field {
			f.expr(n.Left, transfer)
		} else {
			f.expr(n.Left, ordinary)
		}
	case *ast.InfixExpression:
		f.expr(n.Left, ordinary)
		switch rightEvaluation(n) {
		case rightRequired:
			f.expr(n.Right, ordinary)
		case rightConditional:
			f.optional(n.Right)
		}
	case *ast.PropagateExpression:
		f.expr(n.Operand, ordinary)
	default:
		f.operands(expr)
	}
	if t.Kind() == types.Never {
		f.live = nil
	}
}

func (f *ownershipFlow) conditional(n *ast.IfExpression, use ownerUse) {
	f.expr(n.Condition, ordinary)
	if n.Alternative == nil {
		use = discard
	}
	literal, known := n.Condition.(*ast.Boolean)
	entry := maps.Clone(f.live)
	if !known || literal.Value {
		f.statements(n.Consequence.Statements, use)
	}
	if known && literal.Value {
		return
	}
	left := f.live
	f.live = entry
	if n.Alternative != nil {
		f.statements(n.Alternative.Statements, use)
	}
	if !known {
		f.live = mergeOwners(left, f.live)
	}
}

func (f *ownershipFlow) match(n *ast.MatchExpression, use ownerUse) {
	f.expr(n.Subject, ordinary)
	entry := f.live
	var joined liveOwners
	for _, arm := range n.Arms {
		f.live = maps.Clone(entry)
		// A failed guard falls through to a later arm.
		f.depth++
		f.expr(arm.Guard, ordinary)
		f.depth--
		f.statements(arm.Body.Statements, use)
		joined = mergeOwners(joined, f.live)
	}
	f.live = joined
}

func (f *ownershipFlow) optional(expr ast.Expression) {
	skipped := maps.Clone(f.live)
	f.expr(expr, ordinary)
	f.live = mergeOwners(skipped, f.live)
}

// An unrestricted T is copyable in its definition, even when the instantiated
// signature appears to accept a handle. Demand an owned position in the
// original signature (e.g. Handle<S>), not just the specialized one.
func (f *ownershipFlow) call(n *ast.CallExpression) {
	fn := n.Function
	if index, ok := fn.(*ast.IndexExpression); ok && f.result.Analysis.TypeApplications[index] {
		fn = index.Left
	}
	var source *types.Type
	switch v := fn.(type) {
	case *ast.Identifier:
		source = f.bindings[f.result.Analysis.References[v].Binding]
	case *ast.FunctionLiteral:
		source = f.result.functionTemplates[v]
	}
	f.expr(fn, callee)
	var params []types.Parameter
	if signature := unquantified(source); signature.Kind() == types.Function {
		params = signature.Parameters()
	}
	modes := f.result.CallModes[n]
	for i, arg := range n.Arguments {
		if i < len(modes) && modes[i] != semantic.Eager {
			// A thunk can run zero or many times, in its own return scope.
			f.newFlow().expr(arg, ordinary)
			continue
		}
		use := ordinary
		if i < len(params) && f.owned(params[i].Type) {
			use = transfer
		}
		f.expr(arg, use)
	}
}

func (f *ownershipFlow) operands(expr ast.Expression) {
	var elements []ast.Expression
	switch n := expr.(type) {
	case *ast.PrefixExpression:
		f.expr(n.Right, ordinary)
	case *ast.RecordLiteral:
		for _, field := range n.Fields {
			f.expr(field.Value, ordinary)
		}
	case *ast.ArrayLiteral:
		elements = n.Elements
	case *ast.TupleLiteral:
		elements = n.Elements
	case *ast.MatrixLiteral:
		elements = n.Elements
	case *ast.HashMapLiteral:
		for _, pair := range n.Pairs {
			f.expr(pair.Key, ordinary)
			f.expr(pair.Value, ordinary)
		}
	case *ast.IndexExpression:
		f.expr(n.Left, ordinary)
		f.expr(n.Index, ordinary)
		elements = n.AdditionalIndices
	case *ast.SliceExpression:
		f.expr(n.Left, ordinary)
		for _, bound := range n.Bounds() {
			if n.Indexed() {
				f.optional(bound)
			} else {
				f.expr(bound, ordinary)
			}
		}
	}
	for _, el := range elements {
		f.expr(el, ordinary)
	}
}
