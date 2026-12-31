package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type verifiedMatchArm struct {
	pattern     string
	guard, body term
}

// Both selection and safety follow source order. An unsafe guard is
// observable only after its pattern succeeds, even if it would be false.
// Never treat guard safety as another condition that can fall through.
func (e *encoder) match(n *ast.MatchExpression, t *types.Type, env bindings) (term, error) {
	subject, err := e.expression(n.Subject, env)
	if err != nil {
		return term{}, err
	}
	arms := make([]verifiedMatchArm, 0, len(n.Arms))
	for _, arm := range n.Arms {
		checked, err := e.matchArm(arm, matchEncoding{node: n, subject: subject, target: t, env: env})
		if err != nil {
			return term{}, err
		}
		arms = append(arms, checked)
	}
	next := e.matchFallback(t, arms)
	for j := len(arms) - 1; j >= 0; j-- {
		next = e.selectMatchArm(arms[j], next)
	}
	next.safe = all(subject.safe, next.safe)
	return next, nil
}

// A missed match is still unsafe. For maps use a finite arm as its dummy
// value rather than imposing a finiteness constraint on arbitrary junk.
func (e *encoder) matchFallback(t *types.Type, arms []verifiedMatchArm) term {
	if len(arms) != 0 && e.mapSupports[arms[0].body.value] != nil {
		return term{arms[0].body.value, "false", t}
	}
	return term{e.placeholder(t), "false", t}
}

type matchEncoding struct {
	node    *ast.MatchExpression
	subject term
	target  *types.Type
	env     bindings
}

func (e *encoder) matchArm(arm ast.MatchArm, ctx matchEncoding) (verifiedMatchArm, error) {
	local := maps.Clone(ctx.env)
	condition, err := e.pattern(arm.Pattern, ctx.subject.typ, ctx.subject.value, local)
	if err != nil {
		return verifiedMatchArm{}, err
	}
	guard, err := e.matchGuard(arm.Guard, local)
	if err != nil {
		return verifiedMatchArm{}, err
	}
	value, err := e.block(arm.Body, local, false, false)
	if err != nil {
		return verifiedMatchArm{}, err
	}
	value, err = e.widen(ctx.node, value, ctx.target)
	if err != nil {
		return verifiedMatchArm{}, err
	}
	return verifiedMatchArm{pattern: condition, guard: guard, body: value}, nil
}

func (e *encoder) matchGuard(expr ast.Expression, env bindings) (term, error) {
	if expr == nil {
		return term{"true", "true", types.Bool}, nil
	}
	// The expression encoder already rejects shared-state writes and
	// unsupported control transfers. A guard containing propagation
	// must not bypass the strict-expression continuation boundary.
	if hasPropagation(expr) {
		return term{}, unsupported(expr, "propagation in match guard")
	}
	guard, err := e.expression(expr, env)
	if err != nil {
		return term{}, err
	}
	if !types.Equal(guard.typ, types.Bool) {
		return term{}, unsupported(expr, "match guard requires Bool")
	}
	return guard, nil
}

func (e *encoder) selectMatchArm(arm verifiedMatchArm, next term) term {
	take := all(arm.pattern, arm.guard.value)
	value := e.define(e.sort(next.typ), app("ite", take, arm.body.value, next.value))
	matchedSafety := all(arm.guard.safe, app("ite", arm.guard.value, arm.body.safe, next.safe))
	safe := e.define("Bool", app("ite", arm.pattern, matchedSafety, next.safe))
	return e.joinMapKeys(e.result(next.typ, value, safe), arm.body, next)
}

func (e *encoder) tagPattern(p *ast.Pattern, t *types.Type, value string, env bindings) (string, error) {
	switch p.Kind {
	case ast.NonePattern:
		return e.nonePattern(t, value), nil
	case ast.SomePattern:
		if t.Kind() != types.Option {
			return "false", nil
		}
		return e.tagPayloadPattern(p, term{value, "true", t}, 1, env)
	case ast.OkPattern, ast.ErrPattern:
		return e.resultTagPattern(p, term{value, "true", t}, env)
	default:
		return "", unsupported(p, "unsupported tagged pattern")
	}
}

func (e *encoder) tagPayloadPattern(p *ast.Pattern, subject term, v int, env bindings) (string, error) {
	t, value := subject.typ, subject.value
	payloadIndex := v
	if t.Kind() == types.Option {
		payloadIndex = 0
	}
	payload := t.Arguments()[payloadIndex]
	if payload.Kind() == types.Never {
		return "false", nil
	}
	l := e.layouts[t.ID()]
	part, err := e.pattern(p.Payload, payload, l.field(v, 0, value), env)
	if err != nil {
		return "", err
	}
	return all(l.test(v, value), part), nil
}

func (e *encoder) nonePattern(t *types.Type, value string) string {
	switch t.Kind() {
	case types.None:
		return "true"
	case types.Option:
		return e.layouts[t.ID()].test(0, value)
	default:
		return "false"
	}
}

func (e *encoder) resultTagPattern(p *ast.Pattern, subject term, env bindings) (string, error) {
	if subject.typ.Kind() != types.Result {
		return "false", nil
	}
	v := 0
	if p.Kind == ast.ErrPattern {
		v = 1
	}
	return e.tagPayloadPattern(p, subject, v, env)
}
