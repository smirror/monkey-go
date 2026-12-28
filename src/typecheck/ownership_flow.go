package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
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

func (f *ownershipFlow) stopped() bool {
	return f.live == nil || len(f.result.Diagnostics) != 0
}

func (f *ownershipFlow) statements(stmts []ast.Statement, tail ownerUse) {
	for i, stmt := range stmts {
		if f.stopped() {
			return
		}
		use := discard
		if i == len(stmts)-1 {
			use = tail
		}
		f.statement(stmt, use)
	}
}

func (f *ownershipFlow) statement(stmt ast.Statement, use ownerUse) {
	switch n := stmt.(type) {
	case *ast.ExpressionStatement:
		f.expr(n.Expression, use)
	case *ast.LetStatement:
		f.let(n, use)
	case *ast.DestructureStatement:
		f.destructure(n, use)
	case *ast.BlockStatement:
		f.statements(n.Statements, use)
	default:
		f.control(stmt)
	}
}

func (f *ownershipFlow) let(n *ast.LetStatement, use ownerUse) {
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
}

func (f *ownershipFlow) destructure(n *ast.DestructureStatement, use ownerUse) {
	// An empty record pattern consumes a token without binding any
	// aliases. Never reuse the destructure's result.
	empty := n.Pattern.Kind == ast.StructPattern && len(n.Pattern.Elements) == 0
	if use == discard && empty {
		f.expr(n.Value, transfer)
		return
	}
	f.expr(n.Value, ordinary)
}

func (f *ownershipFlow) control(stmt ast.Statement) {
	switch n := stmt.(type) {
	case *ast.ReturnStatement:
		resultUse := transfer
		if f.root {
			resultUse = discard
		}
		f.expr(n.ReturnValue, resultUse)
		f.leave(n, 0, "return")
		f.live = nil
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

func (f *ownershipFlow) conditional(n *ast.IfExpression, use ownerUse) {
	f.expr(n.Condition, ordinary)
	if n.Alternative == nil {
		use = discard
	}
	if literal, known := n.Condition.(*ast.Boolean); known {
		if literal.Value {
			f.statements(n.Consequence.Statements, use)
		} else if n.Alternative != nil {
			f.statements(n.Alternative.Statements, use)
		}
		return
	}
	entry := maps.Clone(f.live)
	f.statements(n.Consequence.Statements, use)
	left := f.live
	f.live = entry
	if n.Alternative != nil {
		f.statements(n.Alternative.Statements, use)
	}
	f.live = f.mergeOwners(n, left, f.live)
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
