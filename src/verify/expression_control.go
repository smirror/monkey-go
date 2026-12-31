package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Capture a sequence of strict operands. Record each completed operation's
// safety immediately: a later exit must not hide a fault in an earlier child.
// Branches and loop headers use independent captures, joined only when taken.
func (e *encoder) capture(eval func() (term, error)) (controlOutcome, error) {
	previous := e.flow
	defer func() { e.flow = previous }()
	out := normalControl(controlUnit("true"))
	e.flow = &out
	v, err := eval()
	if err != nil {
		return controlOutcome{}, err
	}
	e.requireNormal(v.safe)
	out.value.value, out.value.typ = v.value, v.typ
	return out, nil
}

func (e *encoder) requireNormal(safe string) {
	out := e.flow
	if safe == "true" || safe == out.value.safe {
		return
	}
	if out.signal != "0" {
		safe = app("=>", normalSignal(out.signal), safe)
	}
	if out.value.safe == "true" {
		out.value.safe = safe
		return
	}
	out.value.safe = e.define("Bool", all(out.value.safe, safe))
}

// Append a guarded outcome, keeping the first non-normal signal. The returned
// predicate also guards any state changes made *before* that signal.
func (e *encoder) step(out *controlOutcome, guard string, part controlOutcome) string {
	run := normalSignal(out.signal)
	if guard != "true" {
		run = all(run, guard)
	}
	out.value.safe = e.define("Bool", all(out.value.safe, app("=>", run, part.value.safe)))
	out.returned = e.selectReturned(run, part.returned, out.returned)
	out.signal = e.selectSignal(run, part.signal, out.signal)
	return run
}

func (e *encoder) expression(node ast.Expression, env bindings) (term, error) {
	if e.flow == nil {
		return e.standaloneExpression(node, env)
	}
	value, err := e.packedExpression(node, env)
	if err != nil {
		return term{}, err
	}
	// Never has a dummy Bool representation, not a usable runtime value.
	// Any fallthrough here is a failed obligation, never an assumption.
	if value.typ.Kind() == types.Never {
		value.safe = "false"
	}
	e.requireNormal(value.safe)
	return value, nil
}

// Standalone queries (e.g. translation checks) cannot consume an escaping signal.
func (e *encoder) standaloneExpression(node ast.Expression, env bindings) (term, error) {
	out, err := e.controlExpression(node, env)
	if err != nil {
		return term{}, err
	}
	out.value.safe = all(out.value.safe, normalSignal(out.signal))
	return out.value, nil
}

func (e *encoder) controlExpression(n ast.Expression, env bindings) (controlOutcome, error) {
	return e.capture(func() (term, error) { return e.expression(n, env) })
}

// A Never operand has already been required to exit in expression.
func controlBool(t *types.Type) bool {
	return types.Equal(t, types.Bool) || t.Kind() == types.Never
}

func (e *encoder) controlLogical(n *ast.InfixExpression, t *types.Type, left term, env bindings) (term, error) {
	if !controlBool(left.typ) || !controlBool(t) {
		return term{}, unsupported(n, "logical operands")
	}
	take := left.value
	if n.Operator == "||" {
		take = app("not", take)
	}
	right, err := e.guardedExpression(n.Right, env, take)
	if err != nil {
		return term{}, err
	}
	if !controlBool(right.typ) {
		return term{}, unsupported(n, "logical operand")
	}
	return e.result(t, app("ite", take, right.value, left.value), "true"), nil
}

// Keep the fork paired with the bindings it can update. A match guard and
// its body share the same local bindings, including pattern declarations.
type branchScope struct {
	outer, local bindings
}

func (env bindings) branch() branchScope {
	return branchScope{outer: env, local: maps.Clone(env)}
}

// Join faults, transfers and writes under exactly the same evaluation guard.
// Which new declarations escape depends on the enclosing construct.
func (e *encoder) joinBranch(scope branchScope, take string, part controlOutcome) string {
	run := e.step(e.flow, take, part)
	e.mergeLoopState(scope.outer, scope.local, run)
	return run
}

func (e *encoder) guardedExpression(n ast.Expression, env bindings, take string) (term, error) {
	scope := env.branch()
	part, err := e.controlExpression(n, scope.local)
	if err != nil {
		return term{}, err
	}
	run := e.joinBranch(scope, take, part)
	inheritDeclarations(env, scope.local, run)
	return term{part.value.value, "true", part.value.typ}, nil
}

// Join a selected block into the surrounding expression. A returning block
// need not supply a value of the expression type. Widen only on fallthrough.
func (e *encoder) controlArm(block *ast.BlockStatement, t *types.Type, scope branchScope, take string) (string, error) {
	out, err := e.controlBlock(block, scope.local)
	if err != nil {
		return "", err
	}
	e.joinBranch(scope, take, out)
	if t == nil || t.Kind() == types.Never {
		// No normal value needed for an effect-only or non-returning if.
		return "true", nil
	}
	v, err := e.normalBlockValue(block, out, t)
	if err != nil {
		return "", err
	}
	e.requireNormal(app("=>", take, v.safe))
	return v.value, nil
}

func (e *encoder) controlIf(n *ast.IfExpression, t *types.Type, env bindings) (term, error) {
	cond, err := e.expression(n.Condition, env)
	if err != nil {
		return term{}, err
	}
	if !controlBool(cond.typ) {
		return term{}, unsupported(n, "if requires Bool")
	}
	if n.Alternative == nil {
		return e.effectIf(n, t, env, cond.value)
	}
	left, right := env.branch(), env.branch()
	a, err := e.controlArm(n.Consequence, t, left, cond.value)
	if err != nil {
		return term{}, err
	}
	otherwise := app("not", cond.value)
	b, err := e.controlArm(n.Alternative, t, right, otherwise)
	if err != nil {
		return term{}, err
	}
	inheritDeclarations(env, left.local, cond.value)
	inheritDeclarations(env, right.local, otherwise)
	out := e.result(t, app("ite", cond.value, a, b), "true")
	return e.joinMapKeys(out, term{a, "true", t}, term{b, "true", t}), nil
}

func (e *encoder) effectIf(n *ast.IfExpression, t *types.Type, env bindings, take string) (term, error) {
	if !types.Equal(t, types.UnitType) && t.Kind() != types.Never {
		return term{}, unsupported(n, "if without else must yield Unit")
	}
	scope := env.branch()
	_, err := e.controlArm(n.Consequence, nil, scope, take)
	if err != nil {
		return term{}, err
	}
	inheritDeclarations(env, scope.local, take)
	return term{"true", "true", t}, nil
}

// Remaining tracks ordered pattern/guard fallthrough. The independent
// normal signal prevents a guard exit from falling through to a later arm.
func (e *encoder) controlMatch(n *ast.MatchExpression, t *types.Type, env bindings) (term, error) {
	subject, err := e.expression(n.Subject, env)
	if err != nil {
		return term{}, err
	}
	remaining, value := "true", e.placeholder(t)
	for i, arm := range n.Arms {
		scope := env.branch()
		take, err := e.matchSelection(arm, subject, remaining, scope)
		if err != nil {
			return term{}, err
		}
		body, err := e.controlArm(arm.Body, t, scope, take)
		if err != nil {
			return term{}, err
		}
		// A missed match is still unsafe. Use a finite first arm as the
		// fallback rather than constraining an arbitrary placeholder.
		if i == 0 && e.mapSupports[body] != nil {
			value = body
		}
		prev := term{value, "true", t}
		value = e.define(e.sort(t), app("ite", take, body, value))
		e.joinMapKeys(term{value, "true", t}, term{body, "true", t}, prev)
		remaining = e.define("Bool", all(remaining, app("not", take)))
	}
	return term{value, app("not", remaining), t}, nil
}

func (e *encoder) matchSelection(arm ast.MatchArm, subject term, remaining string, scope branchScope) (string, error) {
	pattern, err := e.pattern(arm.Pattern, subject.typ, subject.value, scope.local)
	if err != nil {
		return "", err
	}
	candidate := e.define("Bool", all(remaining, pattern))
	if arm.Guard == nil {
		return candidate, nil
	}
	guard, err := e.controlExpression(arm.Guard, scope.local)
	if err != nil {
		return "", err
	}
	if !controlBool(guard.value.typ) {
		return "", unsupported(arm.Guard, "match guard requires Bool")
	}
	e.joinBranch(scope, candidate, guard)
	return e.define("Bool", all(candidate, guard.value.value)), nil
}
