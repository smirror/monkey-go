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

func (e *encoder) joinLayouts(index int) error {
	root := e.pending[index].root
	for i := root; i < len(e.pending); i++ {
		member := &e.pending[i]
		kind := member.typ.Kind()
		if kind == types.Matrix || kind == types.Tensor ||
			(kind == types.HashMap && types.ScalarBase(member.typ.Arguments()[0]).Kind() != types.Boolean) {
			return fmt.Errorf("recursive nominal layouts through collection storage are unsupported: %s", member.typ)
		}
		member.root = root
		member.recursive = true
	}
	return nil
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
	var signatures, definitions []string
	for _, m := range group {
		l := e.layouts[m.typ.ID()]
		valid, err := e.validFields(l, "x")
		if err != nil {
			return err
		}
		if m.typ.Kind() == types.Array {
			valid = all(inRange(app("seq.len", app("unpack"+l.name, "x")), types.I64), valid)
		}
		equal, err := e.equalFields(l, "x", "y")
		if err != nil {
			return err
		}
		signatures = append(signatures, fmt.Sprintf("(ok%s ((x %s)) Bool)", l.name, l.name), fmt.Sprintf("(eq%s ((x %s) (y %s)) Bool)", l.name, l.name, l.name))
		definitions = append(definitions, valid, equal)
	}
	fmt.Fprintf(&e.out, "(define-funs-rec (%s) (%s))\n", strings.Join(signatures, " "), strings.Join(definitions, " "))
	e.exposeCollections(group, codecs)
	return nil
}
