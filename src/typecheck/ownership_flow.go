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
	live    liveOwners
	depth   int
	root    bool
	loops   map[semantic.LoopID]int
	pending int // depth + 1 of innermost linear argument awaiting invocation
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

func (f *ownershipFlow) mergeOwners(node ast.Node, a, b liveOwners) liveOwners {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	f.checkJoin(node, a, b)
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
			// An explicit empty record pattern consumes a token without
			// binding any aliases. Never reuse the destructure's result.
			if use == discard && n.Pattern.Kind == ast.StructPattern && len(n.Pattern.Elements) == 0 {
				f.expr(n.Value, transfer)
			} else {
				f.expr(n.Value, ordinary)
			}
		case *ast.ReturnStatement:
			resultUse := transfer
			if f.root {
				resultUse = discard
			}
			f.expr(n.ReturnValue, resultUse)
			f.leave(n, 0, "return")
			f.live = nil
		case *ast.BlockStatement:
			f.statements(n.Statements, use)
		case *ast.ForInStatement:
			f.expr(n.Iterable, ordinary)
			f.loop(n, nil, n.Body)
		case *ast.WhileStatement:
			f.loop(n, n.Condition, n.Body)
		case *ast.BreakStatement, *ast.ContinueStatement:
			target := f.result.Analysis.Controls[stmt]
			f.leave(stmt, f.loops[target], stmt.TokenLiteral())
			f.live = nil
		}
	}
}

func (f *ownershipFlow) loop(stmt ast.Statement, condition ast.Expression, body *ast.BlockStatement) {
	entry := f.live
	f.live = maps.Clone(entry)
	f.depth++
	if f.loops == nil {
		f.loops = make(map[semantic.LoopID]int)
	}
	f.loops[f.result.Analysis.Loops[stmt].ID] = f.depth
	if condition != nil {
		f.expr(condition, ordinary)
		f.leave(condition, f.depth, "loop condition")
		if f.live == nil {
			// A repeated condition runs at least once, unlike the body.
			f.depth--
			return
		}
	}
	f.statements(body.Statements, discard)
	f.leave(body, f.depth, "loop back edge")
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
		if canPropagateFailure(f.nodes[n.Operand]) {
			f.leave(n, 0, "? failure return")
		}
	default:
		f.operands(expr)
	}
	if t.Kind() == types.Never {
		f.live = nil
	} else if f.live != nil && use == discard && f.linear(t) && len(f.result.Diagnostics) == 0 {
		f.errorAt(expr.Span(), "discarded linear value %s; consume it or transfer ownership", Display(t))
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
		f.live = f.mergeOwners(n, left, f.live)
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
		if arm.Guard != nil {
			f.expr(arm.Guard, ordinary)
			f.leave(arm.Guard, f.depth, "match guard")
		}
		f.depth--
		f.statements(arm.Body.Statements, use)
		joined = f.mergeOwners(n, joined, f.live)
	}
	f.live = joined
}

func (f *ownershipFlow) optional(expr ast.Expression) {
	skipped := maps.Clone(f.live)
	f.expr(expr, ordinary)
	f.live = f.mergeOwners(expr, skipped, f.live)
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
	pending := f.pending
	modes := f.result.CallModes[n]
	for i, arg := range n.Arguments {
		if i < len(modes) && modes[i] != semantic.Eager {
			// A thunk can run zero or many times, in its own return scope.
			thunk := f.newFlow()
			thunk.expr(arg, ordinary)
			thunk.leave(arg, 0, "lazy argument")
			continue
		}
		use := ordinary
		if i < len(params) && f.owned(params[i].Type) {
			use = transfer
		}
		f.expr(arg, use)
		if f.linear(f.nodes[arg]) {
			// A return or ? in a later argument can bypass the callee.
			f.pending = f.depth + 1
		}
	}
	f.pending = pending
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
