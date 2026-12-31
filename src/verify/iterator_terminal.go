package verify

import "monkey-go/src/types"

func iteratorUnit(sort, emit, value string) string {
	return app("ite", emit, app("seq.unit", value), app("as seq.empty", sort))
}

func (e *encoder) iteratorTerminal(c iteratorCall, p iteratorPlan) (term, error) {
	t := e.nodeType(c.n)
	switch c.name {
	case "collect":
		var units []string
		safe := all(c.safe, p.end)
		for _, s := range p.steps {
			units = append(units, iteratorUnit(e.sort(t), s.emit, s.item.value))
			safe = e.define("Bool", all(safe, s.safe))
		}
		return e.result(t, sequenceUnits(e.sort(t), units), safe), nil
	case "fold":
		return e.iteratorFold(c, p, t)
	case "any", "all", "find":
		return e.iteratorSearch(c, p, t)
	default:
		return term{}, unsupported(c.n, "unsupported Iterator terminal")
	}
}

func (e *encoder) iteratorFold(c iteratorCall, p iteratorPlan, t *types.Type) (term, error) {
	acc, err := e.expression(c.n.Arguments[0], c.env)
	if err != nil {
		return term{}, err
	}
	safe := all(c.safe, acc.safe, p.end)
	acc.safe = "true"
	for _, s := range p.steps {
		v, err := e.iteratorCallback(c, acc, s.item)
		if err != nil {
			return term{}, err
		}
		v, err = e.widen(c.n, v, t)
		if err != nil {
			return term{}, err
		}
		safe = e.define("Bool", all(safe, s.safe, app("=>", s.emit, v.safe)))
		acc.value = e.define(e.sort(t), app("ite", s.emit, v.value, acc.value))
	}
	return e.result(t, acc.value, safe), nil
}

func (e *encoder) iteratorSearch(c iteratorCall, p iteratorPlan, t *types.Type) (term, error) {
	active, safe := "true", c.safe
	result := "false"
	if c.name == "all" {
		result = "true"
	}
	if c.name == "find" {
		result = e.layouts[t.ID()].ctor(0)
	}
	for _, s := range p.steps {
		v, err := e.iteratorCallback(c, s.item)
		if err != nil {
			return term{}, err
		}
		stepSafe := all(s.safe, app("=>", s.emit, v.safe))
		safe = e.define("Bool", all(safe, app("=>", active, stepSafe)))
		stop, answer := v.value, "true"
		if c.name == "all" {
			stop, answer = app("not", v.value), "false"
		}
		if c.name == "find" {
			answer = e.layouts[t.ID()].construct(1, []string{s.item.value})
		}
		hit := e.define("Bool", all(active, s.emit, stop))
		result = e.define(e.sort(t), app("ite", hit, answer, result))
		active = e.define("Bool", all(active, app("not", hit)))
	}
	return e.result(t, result, all(safe, app("=>", active, p.end))), nil
}
