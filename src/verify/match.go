package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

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
