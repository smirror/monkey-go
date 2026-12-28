package verify

import (
	"fmt"
	"monkey-go/src/types"
	"strings"
)

// Pending layouts form the DFS stack. Back edges join the suffix rooted
// at the referenced component. Emit all members of a cycle together.
type pendingLayout struct {
	typ       *types.Type
	root      int
	recursive bool
}

func (e *encoder) joinLayouts(index int) {
	root := e.pending[index].root
	for i := root; i < len(e.pending); i++ {
		member := &e.pending[i]
		member.root = root
		member.recursive = true
	}
}

func (e *encoder) beginLayout(t *types.Type) int {
	if e.registering == nil {
		e.registering = make(map[types.ID]int)
	}
	index := len(e.pending)
	e.registering[t.ID()] = index
	e.pending = append(e.pending, pendingLayout{typ: t, root: index})
	return index
}

func (e *encoder) endLayout(index int) error {
	if e.pending[index].root != index {
		return nil
	}
	group := e.pending[index:]
	e.pending = e.pending[:index]
	for _, m := range group {
		delete(e.registering, m.typ.ID())
	}
	if group[0].recursive {
		return e.declareGroup(group)
	}
	l := e.layouts[group[0].typ.ID()]
	if len(l.variants) > 0 {
		fmt.Fprintf(&e.out, "(declare-datatype %s %s)\n", l.name, e.constructors(l))
	}
	return nil
}

func (e *encoder) constructors(l layout) string {
	var constructors []string
	for v, fields := range l.variants {
		var selectors []string
		for f, field := range fields {
			selectors = append(selectors, app(l.selector(v, f), e.sort(field)))
		}
		constructors = append(constructors, "("+strings.Join(append([]string{l.ctor(v)}, selectors...), " ")+")")
	}
	return "(" + strings.Join(constructors, " ") + ")"
}

// Source integer bounds, finite floats and semantic equality still apply
// at every depth. Recursive predicates fold over the actual finite value.
func (e *encoder) declareGroup(group []pendingLayout) error {
	var sorts, bodies []string
	for _, m := range group {
		l := e.layouts[m.typ.ID()]
		l.recursive = true
		e.layouts[m.typ.ID()] = l
		sorts = append(sorts, app(l.name, "0"))
		bodies = append(bodies, e.constructors(l))
	}
	fmt.Fprintf(&e.out, "(declare-datatypes (%s) (%s))\n", strings.Join(sorts, " "), strings.Join(bodies, " "))
	codecs := e.declareCodecs(group)
	e.predicates = &groupPredicates{}
	for _, m := range group {
		l := e.layouts[m.typ.ID()]
		valid, err := e.validStorage(m.typ, l)
		if err != nil {
			return err
		}
		equal, err := e.equalStorage(m.typ, l)
		if err != nil {
			return err
		}
		e.predicates.add(fmt.Sprintf("(ok%s ((x %s)) Bool)", l.name, l.name), valid)
		e.predicates.add(fmt.Sprintf("(eq%s ((x %s) (y %s)) Bool)", l.name, l.name, l.name), equal)
	}
	fmt.Fprintf(&e.out, "(define-funs-rec (%s) (%s))\n", strings.Join(e.predicates.signatures, " "), strings.Join(e.predicates.definitions, " "))
	e.predicates = nil
	e.exposeCollections(group, codecs)
	return nil
}

// A heterogeneous list comparison may in turn compare elements from the
// current cycle, so its definition belongs in the same recursive group.
type groupPredicates struct {
	signatures, definitions []string
}

func (p *groupPredicates) add(signature, body string) {
	p.signatures = append(p.signatures, signature)
	p.definitions = append(p.definitions, body)
}

func (e *encoder) equalStorage(t *types.Type, l layout) (string, error) {
	if t.Kind() == types.Union {
		return e.equalUnionCases(t, "x", t, "y")
	}
	return e.equalFields(l, "x", "y")
}
