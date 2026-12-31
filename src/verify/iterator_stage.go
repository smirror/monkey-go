package verify

import "monkey-go/src/types"

func (e *encoder) iteratorArgument(c iteratorCall, p iteratorPlan) (term, error) {
	arg, err := e.expression(c.n.Arguments[0], c.env)
	if err != nil {
		return term{}, err
	}
	safe := all(c.safe, arg.safe)
	if c.name == "take" {
		p = e.iteratorTake(p, arg.value)
		return e.rememberIterator(c.n, p, all(safe, app(">=", arg.value, "0")))
	}
	right, err := e.iteratorTrace(c.n, arg)
	if err != nil {
		return term{}, err
	}
	pair := e.nodeType(c.n).Arguments()[0]
	if err := e.register(pair); err != nil {
		return term{}, err
	}
	p = e.iteratorZip(p, right, pair)
	return e.rememberIterator(c.n, p, safe)
}

func (e *encoder) countEmission(count, emit string) string {
	return e.define("Int", app("+", count, app("ite", emit, "1", "0")))
}

func (e *encoder) iteratorTake(p iteratorPlan, limit string) iteratorPlan {
	count := "0"
	for i, s := range p.steps {
		pull := app("<", count, limit)
		p.steps[i].safe = e.define("Bool", app("=>", pull, s.safe))
		p.steps[i].emit = e.define("Bool", all(pull, s.emit))
		count = e.countEmission(count, p.steps[i].emit)
	}
	p.end = app("=>", app("<", count, limit), p.end)
	return p
}

func (e *encoder) iteratorStage(c iteratorCall, p iteratorPlan) (term, error) {
	if c.name == "flatMap" {
		return e.iteratorFlatMap(c, p)
	}
	element := e.nodeType(c.n).Arguments()[0]
	if err := e.iteratorElement(c.n, element); err != nil {
		return term{}, err
	}
	count := "0"
	for i, s := range p.steps {
		if c.name == "enumerate" {
			// The expansion budget is smaller than the i64 index limit.
			p.steps[i].item = e.iteratorPair(element, count, s.item.value)
			count = e.countEmission(count, s.emit)
			continue
		}
		v, err := e.iteratorCallback(c, s.item)
		if err != nil {
			return term{}, err
		}
		p.steps[i].safe = e.define("Bool", all(s.safe, app("=>", s.emit, v.safe)))
		if c.name == "filter" {
			p.steps[i].emit = e.define("Bool", all(s.emit, v.value))
		} else {
			p.steps[i].item = term{v.value, "true", element}
		}
	}
	return e.rememberIterator(c.n, p, c.safe)
}

func (e *encoder) iteratorPair(t *types.Type, a, b string) term {
	value := e.layouts[t.ID()].construct(0, []string{a, b})
	return term{e.define(e.sort(t), value), "true", t}
}

func (e *encoder) iteratorFlatMap(c iteratorCall, outer iteratorPlan) (term, error) {
	p := iteratorPlan{depth: outer.depth}
	pending := "true"
	for _, s := range outer.steps {
		v, err := e.iteratorCallback(c, s.item)
		if err != nil {
			return term{}, err
		}
		inner, err := e.iteratorTrace(c.n, v)
		if err != nil {
			return term{}, err
		}
		p.depth = max(p.depth, inner.depth+1)
		if p.depth > 256 {
			return term{}, unsupported(c.n, "flatMap nesting limit exceeded")
		}
		pending = all(pending, s.safe, app("=>", s.emit, v.safe))
		for _, child := range inner.steps {
			safe := e.define("Bool", all(pending, app("=>", s.emit, child.safe)))
			emit := e.define("Bool", all(s.emit, child.emit))
			p.steps = append(p.steps, iteratorStep{child.item, emit, safe})
			pending = "true"
		}
		// Exhausting this inner plan is only necessary if the consumer
		// asks for more; attach that obligation to the following pull.
		pending = app("=>", s.emit, inner.end)
	}
	p.end = all(pending, outer.end)
	return e.rememberIterator(c.n, p, c.safe)
}

// Compact the right side by emission rank. Safety up to each output is
// separate from exhaustion: a short left side never pulls the right tail.
func (e *encoder) iteratorRight(p iteratorPlan, t *types.Type) (string, string, string) {
	values, checks := []string{}, []string{}
	sort := app("Seq", e.sort(t))
	safe := "true"
	for _, s := range p.steps {
		safe = e.define("Bool", all(safe, s.safe))
		values = append(values, iteratorUnit(sort, s.emit, s.item.value))
		checks = append(checks, iteratorUnit("(Seq Bool)", s.emit, safe))
	}
	return e.define(sort, sequenceUnits(sort, values)), e.define("(Seq Bool)", sequenceUnits("(Seq Bool)", checks)), all(safe, p.end)
}

func (e *encoder) iteratorZip(left, right iteratorPlan, pair *types.Type) iteratorPlan {
	values, checks, end := e.iteratorRight(right, pair.Arguments()[1])
	length := app("seq.len", values)
	index := "0"
	for i, s := range left.steps {
		// At index == length, one extra left value is still requested.
		pull, hit := app("<=", index, length), app("<", index, length)
		rightSafe := app("ite", hit, app("seq.nth", checks, index), end)
		safe := e.define("Bool", app("=>", pull, all(s.safe, app("=>", s.emit, rightSafe))))
		item := e.iteratorPair(pair, s.item.value, app("seq.nth", values, index))
		left.steps[i] = iteratorStep{item, all(s.emit, hit), safe}
		index = e.countEmission(index, s.emit)
	}
	left.end = app("=>", app("<=", index, length), left.end)
	left.depth = max(left.depth, right.depth)
	return left
}
