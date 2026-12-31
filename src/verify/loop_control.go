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
		if label.Present() && !label.Matches(t.label) {
			continue
		}
		if continuing {
			return t.next, nil
		}
		return t.stop, nil
	}
	return "", unsupported(n, "loop control target is not active")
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

// A block has its own continuation, not its own return boundary. Statements
// after a possible exit see the state of the remaining normal paths only.
func (e *encoder) controlBlock(n *ast.BlockStatement, env bindings) (controlOutcome, error) {
	if env == nil {
		env = make(bindings)
	}
	previous := e.flow
	e.flow = nil
	defer func() { e.flow = previous }()
	out := normalControl(controlUnit("true"))
	for _, stmt := range n.Statements {
		if err := e.charge(); err != nil {
			return controlOutcome{}, err
		}
		if decl, ok := stmt.(*ast.LetStatement); ok && e.localArrayCallback(decl, n) {
			continue
		}
		next := env
		if out.signal != "0" {
			next = maps.Clone(env)
		}
		part, err := e.controlStatement(stmt, next)
		if err != nil {
			return controlOutcome{}, err
		}
		run := e.step(&out, "true", part)
		if run != "true" {
			e.mergeStatement(env, next, run)
		}
		out.value.value, out.value.typ = part.value.value, part.value.typ
	}
	return out, nil
}

// New binding IDs are only observable on fallthrough. Existing cells must
// retain earlier writes even when the next statement was skipped.
func (e *encoder) mergeStatement(env, next bindings, run string) {
	e.mergeLoopState(env, next, run)
	inheritDeclarations(env, next, "true")
}

// Only resolved uses can observe these new IDs. Keep the path on which a
// declaration ran: a skipped macro export cannot supply an arbitrary value.
func inheritDeclarations(env, local bindings, guard string) {
	for id, v := range local {
		if _, exists := env[id]; exists {
			continue
		}
		if guard != "true" {
			v.safe = all(guard, v.safe)
		}
		env[id] = v
	}
}

func (e *encoder) controlStatement(stmt ast.Statement, env bindings) (controlOutcome, error) {
	switch n := stmt.(type) {
	case *ast.ReturnStatement:
		return e.controlReturn(n, env)
	case *ast.BreakStatement:
		return e.loopExit(n, n.Label, false)
	case *ast.ContinueStatement:
		return e.loopExit(n, n.Label, true)
	case *ast.WhileStatement:
		return e.whileControl(n, env)
	case *ast.ForInStatement:
		return e.forControl(n, env)
	}
	return e.capture(func() (term, error) { return e.valueStatement(stmt, env) })
}

func (e *encoder) loopExit(n ast.Node, label ast.LoopLabel, continuing bool) (controlOutcome, error) {
	s, err := e.targetFor(n, label, continuing)
	return controlOutcome{value: term{"true", "true", types.NeverType}, signal: s}, err
}

// An inner exit wins over the enclosing return.
func (e *encoder) controlReturn(n *ast.ReturnStatement, env bindings) (controlOutcome, error) {
	if e.controlResult == nil {
		return controlOutcome{}, unsupported(n, "return without a function result")
	}
	out := normalControl(controlUnit("true"))
	var err error
	if n.ReturnValue != nil {
		out, err = e.controlExpression(n.ReturnValue, env)
	}
	if err != nil {
		return controlOutcome{}, err
	}
	v, err := e.widen(n, out.value, e.controlResult)
	if err != nil {
		return controlOutcome{}, err
	}
	e.step(&out, "true", controlOutcome{value: v, signal: "1", returned: v.value})
	out.value = term{"true", out.value.safe, types.NeverType}
	return out, nil
}

// A checked Never block has no normal result. Its dummy value is used
// only under a failed normal-continuation obligation, never as a proof.
func (e *encoder) normalBlockValue(n ast.Node, out controlOutcome, t *types.Type) (term, error) {
	nonReturning := out.value.typ.Kind() == types.Never || e.nodeType(n).Kind() == types.Never
	if out.signal != "0" && nonReturning {
		return term{e.placeholder(t), "false", t}, nil
	}
	return e.widen(n, term{out.value.value, "true", out.value.typ}, t)
}

// Only this function boundary consumes return. A normal completion
// produces the last statement's value; any unresolved loop exit is unsafe.
func (e *encoder) structuredFunction(n *ast.BlockStatement, t *types.Type, env bindings) (term, error) {
	out, err := e.controlBlock(n, env)
	if err != nil {
		return term{}, err
	}
	if out.signal == "0" {
		return e.widen(n, out.value, t)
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
