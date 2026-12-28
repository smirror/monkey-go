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
	if safe != "true" {
		out := e.flow
		out.value.safe = e.define("Bool", all(out.value.safe, app("=>", normalSignal(out.signal), safe)))
	}
}

// Append a guarded outcome, keeping the first non-normal signal. The returned
// predicate also guards any state changes made *before* that signal.
func (e *encoder) step(out *controlOutcome, guard string, part controlOutcome) string {
	run := all(normalSignal(out.signal), guard)
	out.value.safe = e.define("Bool", all(out.value.safe, app("=>", run, part.value.safe)))
	out.returned = e.selectReturned(run, part.returned, out.returned)
	out.signal = e.selectSignal(run, part.signal, out.signal)
	return run
}

func (e *encoder) expression(node ast.Expression, env bindings) (term, error) {
	if e.flow == nil {
		return e.packedExpression(node, env)
	}
	// A subtree without transfers already guards all its own safety checks
	// (including skipped operands and coordinates). Consume it atomically.
	outer := e.flow
	if !hasControl(node) {
		e.flow = nil
	}
	value, err := e.packedExpression(node, env)
	e.flow = outer
	if err == nil {
		// Never has a dummy Bool representation, not a usable runtime value.
		// Any fallthrough here is a failed obligation, never an assumption.
		if value.typ.Kind() == types.Never {
			value.safe = "false"
		}
		e.requireNormal(value.safe)
	}
	return value, err
}

func (e *encoder) controlExpression(n ast.Expression, env bindings) (controlOutcome, error) {
	return e.capture(func() (term, error) { return e.expression(n, env) })
}

// A Never operand has already been required to exit in expression.
func controlBool(t *types.Type) bool {
	return types.Equal(t, types.Bool) || t.Kind() == types.Never
}

func (e *encoder) controlLogical(n *ast.InfixExpression, t *types.Type, left term, env bindings) (term, error) {
	rightEnv := maps.Clone(env)
	right, err := e.controlExpression(n.Right, rightEnv)
	if err != nil {
		return term{}, err
	}
	if !controlBool(left.typ) || !controlBool(right.value.typ) || !controlBool(t) {
		return term{}, unsupported(n, "logical operands")
	}
	take := left.value
	if n.Operator == "||" {
		take = app("not", take)
	}
	run := e.step(e.flow, take, right)
	e.mergeLoopState(env, rightEnv, run)
	return e.result(t, app("ite", take, right.value.value, left.value), "true"), nil
}

// Join a selected block into the surrounding expression. A returning block
// need not supply a value of the expression type. Widen only on fallthrough.
func (e *encoder) controlArm(block *ast.BlockStatement, t *types.Type, env, local bindings, take string) (string, error) {
	out, err := e.scopedControlBlock(block, local)
	if err != nil {
		return "", err
	}
	run := e.step(e.flow, take, out)
	e.mergeLoopState(env, local, run)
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
		if !types.Equal(t, types.UnitType) && t.Kind() != types.Never {
			return term{}, unsupported(n, "if without else must yield Unit")
		}
		_, err = e.controlArm(n.Consequence, nil, env, maps.Clone(env), cond.value)
		return term{"true", "true", t}, err
	}
	left, right := maps.Clone(env), maps.Clone(env)
	a, err := e.controlArm(n.Consequence, t, env, left, cond.value)
	if err != nil {
		return term{}, err
	}
	b, err := e.controlArm(n.Alternative, t, env, right, app("not", cond.value))
	if err != nil {
		return term{}, err
	}
	return e.result(t, app("ite", cond.value, a, b), "true"), nil
}

// Remaining tracks ordered pattern/guard fallthrough. The independent
// normal signal prevents a guard exit from falling through to a later arm.
func (e *encoder) controlMatch(n *ast.MatchExpression, t *types.Type, env bindings) (term, error) {
	subject, err := e.expression(n.Subject, env)
	if err != nil {
		return term{}, err
	}
	remaining, value := "true", e.placeholder(t)
	for _, arm := range n.Arms {
		local := maps.Clone(env)
		pattern, err := e.pattern(arm.Pattern, subject.typ, subject.value, local)
		if err != nil {
			return term{}, err
		}
		take := all(remaining, pattern)
		if arm.Guard != nil {
			guard, err := e.capture(func() (term, error) { return e.matchGuard(arm.Guard, local) })
			if err != nil {
				return term{}, err
			}
			run := e.step(e.flow, take, guard)
			e.mergeLoopState(env, local, run)
			take = all(take, guard.value.value)
		}
		take = e.define("Bool", take)
		body, err := e.controlArm(arm.Body, t, env, local, take)
		if err != nil {
			return term{}, err
		}
		value = e.define(e.sort(t), app("ite", take, body, value))
		remaining = e.define("Bool", all(remaining, app("not", take)))
	}
	return term{value, app("not", remaining), t}, nil
}
