package verify

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type unionCase struct {
	typ          *types.Type
	value, guard string
}

func (e *encoder) unionCases(t *types.Type, value string) []unionCase {
	if t.Kind() != types.Union {
		return []unionCase{{t, value, "true"}}
	}
	l := e.layouts[t.ID()]
	var out []unionCase
	for i, member := range t.Arguments() {
		payload := e.layouts[types.NoneType.ID()].ctor(0)
		if member.Kind() != types.None {
			payload = l.field(i, 0, value)
		}
		out = append(out, unionCase{member, payload, l.test(i, value)})
	}
	return out
}

func (e *encoder) wrapUnion(t *types.Type, index int, v term) string {
	l := e.layouts[t.ID()]
	if t.Arguments()[index].Kind() == types.None {
		return l.ctor(index)
	}
	return l.construct(index, []string{v.value})
}

// Convert each represented source alternative. Unselected selectors never
// justify an obligation; a failed narrowed read remains a counterexample.
func (e *encoder) convertUnion(n ast.Node, v term, t *types.Type, narrow bool) (term, error) {
	value, safe := e.placeholder(t), "false"
	for _, member := range e.unionCases(v.typ, v.value) {
		if err := e.charge(); err != nil {
			return term{}, err
		}
		part := term{member.value, "true", member.typ}
		var err error
		if narrow {
			part, err = e.refine(n, part, t)
		} else {
			part, err = e.widen(n, part, t)
		}
		if err != nil {
			return term{}, err
		}
		value = e.define(e.sort(t), app("ite", member.guard, part.value, value))
		safe = e.define("Bool", app("ite", member.guard, part.safe, safe))
	}
	return e.result(t, value, all(v.safe, safe)), nil
}

func (e *encoder) intoUnion(n ast.Node, v term, t *types.Type, narrow bool) (term, error) {
	members := t.Arguments()
	// Prefer an exact member: the tag is representational only.
	for i, member := range members {
		if types.Equal(v.typ, member) {
			return e.result(t, e.wrapUnion(t, i, v), v.safe), nil
		}
	}
	if !narrow {
		for i, member := range members {
			if types.Assignable(v.typ, member) {
				part, err := e.widen(n, v, member)
				if err != nil {
					return term{}, err
				}
				return e.result(t, e.wrapUnion(t, i, part), part.safe), nil
			}
		}
		return term{}, unsupported(n, "no compatible union member")
	}
	value, safe := e.placeholder(t), "false"
	for i, member := range members {
		if err := e.charge(); err != nil {
			return term{}, err
		}
		part, err := e.refine(n, term{v.value, "true", v.typ}, member)
		if err != nil {
			return term{}, err
		}
		value = e.define(e.sort(t), app("ite", part.safe, e.wrapUnion(t, i, part), value))
		safe = e.define("Bool", app("or", safe, part.safe))
	}
	return e.result(t, value, all(v.safe, safe)), nil
}

func (e *encoder) convertOption(n ast.Node, v term, t *types.Type, narrow bool) (term, error) {
	from, to := v.typ.Arguments()[0], t.Arguments()[0]
	src, dst := e.layouts[v.typ.ID()], e.layouts[t.ID()]
	present := src.test(1, v.value)
	if from.Kind() == types.Never || to.Kind() == types.Never {
		return e.result(t, dst.ctor(0), all(v.safe, app("not", present))), nil
	}
	part := term{src.field(1, 0, v.value), "true", from}
	var err error
	if narrow {
		part, err = e.refine(n, part, to)
	} else {
		part, err = e.widen(n, part, to)
	}
	if err != nil {
		return term{}, err
	}
	return e.result(t, app("ite", present, dst.construct(1, []string{part.value}), dst.ctor(0)), all(v.safe, app("=>", present, part.safe))), nil
}

// Dispatch the checked pattern over possible runtime alternatives. A
// binder's conversion is guarded by the *match*, not part of whether the
// match takes place. Missing binders on incompatible branches are unsafe
// if ever read, never a reason to skip a real arm.
func (e *encoder) unionPattern(p *ast.Pattern, t *types.Type, value string, env bindings) (string, error) {
	type arm struct {
		guard    string
		bindings bindings
	}
	var arms []arm
	var conditions []string
	for _, member := range e.unionCases(t, value) {
		local := maps.Clone(env)
		condition, err := e.pattern(p, member.typ, member.value, local)
		if err != nil {
			return "", err
		}
		guard := all(member.guard, condition)
		arms = append(arms, arm{guard, local})
		conditions = append(conditions, guard)
	}
	for _, binder := range p.Binders() {
		id := e.analysis.Declarations[binder]
		if id == 0 {
			return "", unsupported(p, "missing union pattern binding")
		}
		target := e.bindingType(id)
		if err := e.register(target); err != nil {
			return "", err
		}
		v, safe := e.placeholder(target), "false"
		for _, arm := range arms {
			if part, ok := arm.bindings[id]; ok {
				if !types.Equal(part.typ, target) {
					return "", fmt.Errorf("union pattern binding type mismatch")
				}
				v = e.define(e.sort(target), app("ite", arm.guard, part.value, v))
				safe = e.define("Bool", app("ite", arm.guard, part.safe, safe))
			}
		}
		env[id] = term{v, safe, target}
	}
	return any(conditions...), nil
}

func any(parts ...string) string {
	switch len(parts) {
	case 0:
		return "false"
	case 1:
		return parts[0]
	default:
		return app("or", parts...)
	}
}
