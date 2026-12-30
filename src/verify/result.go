package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Never is represented by a dummy Bool only inside unreachable payloads.
// Every input validity constraint excludes any constructor carrying Never.
func (e *encoder) convertResult(n ast.Node, v term, t *types.Type, refine bool) (term, error) {
	from, to := v.typ.Arguments(), t.Arguments()
	src, dst := e.layouts[v.typ.ID()], e.layouts[t.ID()]
	out := e.placeholder(t)
	safe := v.safe
	for i := 1; i >= 0; i-- {
		if from[i].Kind() == types.Never {
			continue
		}
		guard := src.test(i, v.value)
		if to[i].Kind() == types.Never {
			if !refine {
				return term{}, unsupported(n, "Result widening removes inhabited variant")
			}
			safe = all(safe, app("not", guard))
			continue
		}
		p := term{src.field(i, 0, v.value), "true", from[i]}
		var err error
		if refine {
			p, err = e.refine(n, p, to[i])
		} else {
			p, err = e.widen(n, p, to[i])
		}
		if err != nil {
			return term{}, err
		}
		safe = all(safe, app("=>", guard, p.safe))
		out = app("ite", guard, dst.construct(i, []string{p.value}), out)
	}
	return e.result(t, out, safe), nil
}

func (e *encoder) resultMethod(n ast.Node, name string, r term, args []term, t *types.Type) (term, error) {
	l := e.layouts[r.typ.ID()]
	ok := l.test(0, r.value)
	payload := r.typ.Arguments()
	switch name {
	case "isOk":
		if len(args) == 0 && types.Equal(t, types.Bool) {
			return e.result(t, ok, r.safe), nil
		}
	case "errorValue":
		if len(args) == 0 && t.Kind() == types.Option && types.Equal(t.Arguments()[0], payload[1]) {
			dst := e.layouts[t.ID()]
			if payload[1].Kind() == types.Never {
				return e.result(t, dst.ctor(0), r.safe), nil
			}
			return e.result(t, app("ite", ok, dst.ctor(0), dst.construct(1, []string{l.field(1, 0, r.value)})), r.safe), nil
		}
	case "unwrapOr":
		if len(args) == 1 {
			fallback, err := e.widen(n, args[0], t)
			if err != nil {
				return term{}, err
			}
			if payload[0].Kind() == types.Never {
				return e.result(t, fallback.value, all(r.safe, fallback.safe)), nil
			}
			v, err := e.widen(n, term{l.field(0, 0, r.value), "true", payload[0]}, t)
			if err != nil {
				return term{}, err
			}
			out := e.result(t, app("ite", ok, v.value, fallback.value), all(r.safe, fallback.safe, app("=>", ok, v.safe)))
			return e.sameShape(out, r), nil
		}
	}
	return term{}, unsupported(n, "unsupported Result method "+name)
}
