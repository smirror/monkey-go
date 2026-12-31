package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

// The normal signal is 0; 1 denotes a return to this function. Each
// active loop has two distinct codes for its own break and continue.
// The optional returned SMT value is meaningful only for signal 1.
type controlOutcome struct {
	value            term
	signal, returned string
}

type loopTarget struct {
	label      ast.LoopLabel
	stop, next string
}

func normalControl(v term) controlOutcome { return controlOutcome{value: v, signal: "0"} }
func controlUnit(safe string) term        { return term{"true", safe, types.UnitType} }

func (e *encoder) enterLoop(label ast.LoopLabel) loopTarget {
	e.next++
	t := loopTarget{label: label, stop: strconv.Itoa(2*e.next + 2), next: strconv.Itoa(2*e.next + 3)}
	e.loopTargets = append(e.loopTargets, t)
	return t
}
func (e *encoder) leaveLoop() { e.loopTargets = e.loopTargets[:len(e.loopTargets)-1] }

func (e *encoder) targetFor(n ast.Node, label ast.LoopLabel, continuing bool) (string, error) {
	for i := len(e.loopTargets) - 1; i >= 0; i-- {
		t := e.loopTargets[i]
		if !label.Present() || label.Matches(t.label) {
			if continuing {
				return t.next, nil
			}
			return t.stop, nil
		}
	}
	return "", unsupported(n, "loop control target is not active")
}

func hasControl(n ast.Node, returnsOnly bool) bool {
	found := false
	ast.Rewrite(n, func(x ast.Node) (ast.Node, bool) {
		if found {
			return x, false
		}
		switch x.(type) {
		case *ast.FunctionLiteral, *ast.MacroLiteral:
			return x, false
		case *ast.ReturnStatement:
			found = true
			return x, false
		case *ast.BreakStatement, *ast.ContinueStatement:
			if !returnsOnly {
				found = true
				return x, false
			}
		}
		return x, true
	})
	return found
}
func needsReturnControl(n *ast.BlockStatement) bool {
	for i, stmt := range n.Statements {
		if tail, ok := stmt.(*ast.ReturnStatement); ok && i == len(n.Statements)-1 && tail.ReturnValue != nil {
			if hasControl(tail.ReturnValue, true) {
				return true
			}
			continue
		}
		if hasControl(stmt, true) {
			return true
		}
	}
	return false
}

// An absent returned value is irrelevant on non-return paths. Choosing the
// other branch in that case avoids generating untyped dummy SMT expressions.
func (e *encoder) selectReturned(cond, a, b string) string {
	if a == "" {
		return b
	}
	if b == "" || a == b {
		return a
	}
	return e.define(e.sort(e.controlResult), app("ite", cond, a, b))
}
func (e *encoder) selectSignal(cond, a, b string) string {
	if a == b {
		return a
	}
	if cond == "true" {
		return a
	}
	return e.define("Int", app("ite", cond, a, b))
}
func normalSignal(s string) string {
	if s == "0" {
		return "true"
	}
	return app("=", s, "0")
}

func (e *encoder) scopedControlBlock(n *ast.BlockStatement, env bindings) (controlOutcome, error) {
	if !hasControl(n, false) {
		v, err := e.block(n, env, false, true)
		return normalControl(v), err
	}
	return e.controlBlock(n, env)
}

// Translate every statement, including unsupported unreachable syntax,
// but commit its effects and require safety only on normal paths. New
// declarations are scoped to the current block, not to its parent.
func (e *encoder) controlBlock(n *ast.BlockStatement, env bindings) (controlOutcome, error) {
	out := normalControl(controlUnit("true"))
	safe := "true"
	for _, stmt := range n.Statements {
		if err := e.charge(); err != nil {
			return controlOutcome{}, err
		}
		run := normalSignal(out.signal)
		next := maps.Clone(env)
		part, err := e.controlStatement(n, stmt, next)
		if err != nil {
			return controlOutcome{}, err
		}
		safe = e.define("Bool", all(safe, app("=>", run, part.value.safe)))
		e.mergeLoopState(env, next, run)
		for id, value := range next {
			if _, ok := env[id]; !ok {
				env[id] = value
			}
		}
		out.returned = e.selectReturned(run, part.returned, out.returned)
		out.signal = e.selectSignal(run, part.signal, out.signal)
		out.value = part.value
	}
	out.value.safe = safe
	return out, nil
}

func (e *encoder) controlStatement(block *ast.BlockStatement, stmt ast.Statement, env bindings) (controlOutcome, error) {
	switch n := stmt.(type) {
	case *ast.ReturnStatement:
		if e.controlResult == nil {
			return controlOutcome{}, unsupported(n, "return without a function result")
		}
		v := controlUnit("true")
		if n.ReturnValue != nil {
			if hasControl(n.ReturnValue, false) {
				return controlOutcome{}, unsupported(n, "control transfer inside a return expression")
			}
			var err error
			v, err = e.statementValue(n.ReturnValue, env, true)
			if err != nil {
				return controlOutcome{}, err
			}
		}
		v, err := e.widen(n, v, e.controlResult)
		if err != nil {
			return controlOutcome{}, err
		}
		return controlOutcome{value: controlUnit(v.safe), signal: "1", returned: v.value}, nil
	case *ast.BreakStatement:
		s, err := e.targetFor(n, n.Label, false)
		return controlOutcome{value: controlUnit("true"), signal: s}, err
	case *ast.ContinueStatement:
		s, err := e.targetFor(n, n.Label, true)
		return controlOutcome{value: controlUnit("true"), signal: s}, err
	case *ast.WhileStatement:
		if e.maxLoopIterations == 0 {
			return controlOutcome{}, unsupported(n, "while requires explicit loop verification")
		}
		if hasControl(n.Condition, false) {
			return controlOutcome{}, unsupported(n, "control transfer in loop condition")
		}
		return e.whileControl(n, env)
	case *ast.ForInStatement:
		if e.maxLoopIterations == 0 {
			return controlOutcome{}, unsupported(n, "for requires explicit loop verification")
		}
		if hasControl(n.Iterable, false) {
			return controlOutcome{}, unsupported(n, "control transfer in loop iterable")
		}
		return e.forControl(n, env)
	case *ast.ExpressionStatement:
		if branch, ok := n.Expression.(*ast.IfExpression); ok && hasControl(branch, false) {
			return e.controlIf(branch, env)
		}
	}
	if hasControl(stmt, false) {
		return controlOutcome{}, unsupported(stmt, "control transfer requires a statement-level context")
	}
	one := *block
	one.Statements = []ast.Statement{stmt}
	v, err := e.block(&one, env, false, true)
	return normalControl(v), err
}

// A checked Never block has no normal result. Its dummy value is used
// only under a failed normal-continuation obligation, never as a proof.
func (e *encoder) normalBlockValue(n ast.Node, out controlOutcome, t *types.Type) (term, error) {
	if out.signal != "0" && e.nodeType(n).Kind() == types.Never {
		return term{e.placeholder(t), "false", t}, nil
	}
	return e.widen(n, term{out.value.value, "true", out.value.typ}, t)
}

func (e *encoder) controlIf(n *ast.IfExpression, env bindings) (controlOutcome, error) {
	if hasControl(n.Condition, false) {
		return controlOutcome{}, unsupported(n, "control transfer in if condition")
	}
	cond, err := e.expression(n.Condition, env)
	if err != nil {
		return controlOutcome{}, err
	}
	if !types.Equal(cond.typ, types.Bool) {
		return controlOutcome{}, unsupported(n, "control if requires Bool")
	}
	t := e.nodeType(n)
	if err := e.register(t); err != nil {
		return controlOutcome{}, unsupported(n, err.Error())
	}
	left, right := maps.Clone(env), maps.Clone(env)
	a, err := e.scopedControlBlock(n.Consequence, left)
	if err != nil {
		return controlOutcome{}, err
	}
	b := normalControl(controlUnit("true"))
	if n.Alternative != nil {
		b, err = e.scopedControlBlock(n.Alternative, right)
		if err != nil {
			return controlOutcome{}, err
		}
	}
	e.mergeLoopState(env, right, app("not", cond.value))
	e.mergeLoopState(env, left, cond.value)
	safe := all(cond.safe, app("ite", cond.value, a.value.safe, b.value.safe))
	signal := e.selectSignal(cond.value, a.signal, b.signal)
	returned := e.selectReturned(cond.value, a.returned, b.returned)
	if n.Alternative == nil {
		return controlOutcome{value: controlUnit(safe), signal: signal, returned: returned}, nil
	}
	av, err := e.normalBlockValue(n.Consequence, a, t)
	if err != nil {
		return controlOutcome{}, err
	}
	bv, err := e.normalBlockValue(n.Alternative, b, t)
	if err != nil {
		return controlOutcome{}, err
	}
	safe = all(safe, app("=>", all(cond.value, normalSignal(a.signal)), av.safe),
		app("=>", all(app("not", cond.value), normalSignal(b.signal)), bv.safe))
	return controlOutcome{value: e.result(t, app("ite", cond.value, av.value, bv.value), safe), signal: signal, returned: returned}, nil
}

// Only this function boundary consumes return. A normal completion
// produces the last statement's value; any unresolved loop exit is unsafe.
func (e *encoder) structuredFunction(n *ast.BlockStatement, t *types.Type, env bindings) (term, error) {
	out, err := e.controlBlock(n, env)
	if err != nil {
		return term{}, err
	}
	normal, err := e.normalBlockValue(n, out, t)
	if err != nil {
		return term{}, err
	}
	safe := all(out.value.safe, any(normalSignal(out.signal), app("=", out.signal, "1")),
		app("=>", normalSignal(out.signal), normal.safe))
	if out.returned == "" {
		return e.result(t, normal.value, all(safe, normalSignal(out.signal))), nil
	}
	return e.result(t, app("ite", app("=", out.signal, "1"), out.returned, normal.value), safe), nil
}

// A loop consumes only its own codes; a return or control targeting
// an outer loop terminates this iteration and propagates unchanged.
func (e *encoder) loopTransition(t loopTarget, run string, body controlOutcome, out *controlOutcome) string {
	if body.signal == "0" {
		return run
	}
	nonlocal := all(run, app("distinct", body.signal, "0"), app("distinct", body.signal, t.stop), app("distinct", body.signal, t.next))
	out.signal = e.selectSignal(nonlocal, body.signal, out.signal)
	out.returned = e.selectReturned(run, body.returned, out.returned)
	return e.define("Bool", all(run, any(normalSignal(body.signal), app("=", body.signal, t.next))))
}

// Plain expression contexts cannot transport nonlocal signals. Preserve
// the existing loop entry points and fail closed on any escaping signal.
func (e *encoder) plainLoop(out controlOutcome, err error) (term, error) {
	if err != nil {
		return term{}, err
	}
	out.value.safe = all(out.value.safe, normalSignal(out.signal))
	return out.value, nil
}
