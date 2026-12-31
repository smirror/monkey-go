package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
	"unicode/utf8"
)

func (e *encoder) iteratorLimit() int {
	if e.maxLoopIterations != 0 {
		return e.maxLoopIterations
	}
	return 16
}

func (e *encoder) iteratorSource(n *ast.CallExpression, r term) (term, error) {
	if r.typ.Kind() == types.Range {
		p, err := e.iteratorTrace(n, r)
		if err != nil {
			return term{}, err
		}
		return e.rememberIterator(n, p, r.safe)
	}
	source, limit := e.iteratorSequence(r)
	// Keep one guarded candidate even for a known empty source, so
	// unsupported callback syntax is diagnosed independently of demand.
	limit = max(1, limit)
	length := app("seq.len", source)
	p := iteratorPlan{end: app("<=", length, strconv.Itoa(limit))}
	element := e.nodeType(n).Arguments()[0]
	if err := e.iteratorElement(n, element); err != nil {
		return term{}, err
	}
	for i := range limit {
		index := strconv.Itoa(i)
		item := term{app("seq.nth", source, index), "true", element}
		p.steps = append(p.steps, iteratorStep{item, app("<", index, length), "true"})
	}
	return e.rememberIterator(n, p, r.safe)
}

func (e *encoder) iteratorSequence(r term) (string, int) {
	limit := e.iteratorLimit()
	if r.typ.Kind() == types.String {
		if text, known := e.knownText[r.value]; known {
			limit = min(limit, utf8.RuneCountInString(text))
		}
		return e.define(app("Seq", textSort), e.textUnits(r.value)), limit
	}
	if shape := e.knownShapes[r.value]; len(shape) == 1 {
		limit = min(limit, shape[0])
	}
	return r.value, limit
}

type iteratorProgression struct{ start, stop, step string }

// A mathematical advance past i64 cannot satisfy the exclusive stop
// comparison, matching the runtime's stop-on-overflow rule.
func (r iteratorProgression) at(i int) iteratorStep {
	value := app("+", r.start, app("*", strconv.Itoa(i), r.step))
	emit := app("ite", app(">", r.step, "0"), app("<", value, r.stop), app(">", value, r.stop))
	return iteratorStep{term{value, "true", types.I64}, emit, "true"}
}

func (e *encoder) iteratorRange(n *ast.CallExpression, env bindings) (term, error) {
	var args []string
	safe := "true"
	for _, expr := range n.Arguments {
		v, err := e.expression(expr, env)
		if err != nil {
			return term{}, err
		}
		if !types.Equal(v.typ, types.I64) {
			return term{}, unsupported(n, "range arguments must be i64")
		}
		args = append(args, v.value)
		safe = all(safe, v.safe)
	}
	r := iteratorProgression{"0", args[0], "1"}
	if len(args) > 1 {
		r.start, r.stop = args[0], args[1]
	}
	if len(args) == 3 {
		r.step = args[2]
	}
	p := iteratorPlan{end: app("not", r.at(e.iteratorLimit()).emit)}
	for i := range e.iteratorLimit() {
		p.steps = append(p.steps, r.at(i))
	}
	return e.rememberIterator(n, p, all(safe, app("distinct", r.step, "0")))
}

func (e *encoder) iteratorUnfold(n *ast.CallExpression, env bindings) (term, error) {
	seed, err := e.expression(n.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	element := e.nodeType(n).Arguments()[0]
	if err := e.iteratorElement(n, element); err != nil {
		return term{}, err
	}
	pair, _ := types.Apply(types.Tuple, element, seed.typ)
	option, _ := types.Apply(types.Option, pair)
	state := term{seed.value, "true", seed.typ}
	call := iteratorCall{n, "unfold", env, seed.safe}
	active := "true"
	p := iteratorPlan{}
	for i := 0; i <= e.iteratorLimit(); i++ {
		v, err := e.iteratorCallback(call, state)
		if err != nil {
			return term{}, err
		}
		v, err = e.widen(n, v, option)
		if err != nil {
			return term{}, err
		}
		step, next := e.unfoldStep(v, active)
		// One more requested step must safely return None. A take or
		// short-circuiting consumer need not request that step at all.
		if i == e.iteratorLimit() {
			p.end = all(step.safe, app("not", step.emit))
			break
		}
		p.steps = append(p.steps, step)
		active, state = step.emit, next
	}
	return e.rememberIterator(n, p, seed.safe)
}

func (e *encoder) unfoldStep(v term, active string) (iteratorStep, term) {
	option := e.layouts[v.typ.ID()]
	pair := e.layouts[v.typ.Arguments()[0].ID()]
	payload := option.field(1, 0, v.value)
	item := term{pair.field(0, 0, payload), "true", pair.variants[0][0]}
	next := term{pair.field(0, 1, payload), "true", pair.variants[0][1]}
	emit := e.define("Bool", all(active, option.test(1, v.value)))
	return iteratorStep{item, emit, app("=>", active, v.safe)}, next
}
