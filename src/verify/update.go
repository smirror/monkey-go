package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// A captured slot retains the original parent, coordinates and layout.
// Rebuilding inside-out matches the interpreter's value updates without
// mutating copied aliases or evaluating index expressions a second time.
type valueSlot struct {
	parent   term
	field    int
	position string
}

func (s valueSlot) replace(e *encoder, v term) term {
	p := s.parent
	switch p.typ.Kind() {
	case types.Struct:
		l := e.layouts[p.typ.ID()]
		fields := make([]string, len(l.variants[0]))
		for i := range fields {
			fields[i] = l.field(0, i, p.value)
		}
		fields[s.field] = v.value
		return term{e.define(e.sort(p.typ), l.construct(0, fields)), "true", p.typ}
	case types.HashMap:
		opt := e.mapOption(p.typ)
		value := e.layouts[p.typ.ID()].mapWrite(p.value, s.position, opt.construct(1, []string{v.value}))
		out := term{e.define(e.sort(p.typ), value), "true", p.typ}
		return e.inheritMapKeys(out, p, s.position)
	case types.Array, types.Tensor, types.Matrix:
		m := e.sequenceLayout(p)
		data := sequenceReplace(m.data, s.position, v.value)
		return e.sameShape(e.result(p.typ, e.packSequence(p.typ, m.shape, data), "true"), p)
	default:
		panic("unvalidated value update slot")
	}
}

func sequenceReplace(s, i, v string) string {
	next := app("+", i, "1")
	return app("seq.++", app("seq.extract", s, "0", i), app("seq.unit", v), app("seq.extract", s, next, app("-", app("seq.len", s), next)))
}

// A target snapshots the root and every parent before the RHS. Even if a
// coordinate or the RHS rebinds that root, the store uses the captured path.
type updateTarget struct {
	id    semantic.BindingID
	old   term
	slots []valueSlot
}

func (e *encoder) assignment(n *ast.InfixExpression, t *types.Type, env bindings) (term, error) {
	if !e.localState() {
		return term{}, unsupported(n, "assignment requires explicit local-state verification")
	}
	target, err := e.captureTarget(n, env)
	if err != nil {
		return term{}, err
	}
	right, err := e.expression(n.Right, env)
	if err != nil {
		return term{}, err
	}
	if t.Kind() == types.Never {
		return term{"true", "false", t}, nil
	}
	value, err := e.assignedValue(n, t, target.old, right)
	if err != nil {
		return term{}, err
	}
	e.storeTarget(target, env, value)
	return value, nil
}

func (e *encoder) assignedValue(n *ast.InfixExpression, t *types.Type, old, right term) (term, error) {
	if !types.Equal(t, old.typ) {
		return term{}, unsupported(n, "assignment result type mismatch")
	}
	if n.Operator == token.ASSIGN {
		return e.widen(n, right, t)
	}
	op := *n
	op.Operator = token.CompoundOperator(n.Operator)
	return e.strictBinary(&op, t, old, right)
}

func (e *encoder) storeTarget(target updateTarget, env bindings, value term) {
	for i := len(target.slots) - 1; i >= 0; i-- {
		value = target.slots[i].replace(e, value)
	}
	// An exit in either the target or the RHS skips this store, not writes
	// already performed while evaluating its operands.
	if e.flow.signal != "0" {
		previous := env[target.id]
		value.value = e.define(e.sort(previous.typ), app("ite", normalSignal(e.flow.signal), value.value, previous.value))
	}
	env[target.id] = term{value.value, env[target.id].safe, value.typ}
}

func (e *encoder) captureTarget(n *ast.InfixExpression, env bindings) (updateTarget, error) {
	path := ast.AssignmentPathOf(n.Left)
	if path.Root == nil {
		return updateTarget{}, unsupported(n, "unsupported assignment path")
	}
	target, err := e.mutableRoot(path.Root, env)
	if err != nil {
		return updateTarget{}, err
	}
	for i, step := range path.Steps {
		insert := n.Operator == token.ASSIGN && i == len(path.Steps)-1
		if err := e.captureAccess(&target, step, env, insert); err != nil {
			return updateTarget{}, err
		}
	}
	return target, nil
}

func (e *encoder) mutableRoot(name *ast.Identifier, env bindings) (updateTarget, error) {
	ref := e.analysis.References[name]
	root, present := env[ref.Binding]
	if !present || !e.analysis.Bindings[ref.Binding].Mutable {
		return updateTarget{}, unsupported(name, "assignment requires a mutable local value")
	}
	if ref.Use != semantic.Write && ref.Use != semantic.ReadWrite {
		return updateTarget{}, unsupported(name, "not a write reference")
	}
	target := updateTarget{id: ref.Binding, old: root}
	e.requireNormal(root.safe)
	return target, nil
}

func (e *encoder) captureAccess(target *updateTarget, step ast.Expression, env bindings, insert bool) error {
	var err error
	switch n := step.(type) {
	case *ast.FieldExpression:
		err = e.captureField(target, n)
	case *ast.IndexExpression:
		if e.analysis.TypeApplications[n] {
			return unsupported(n, "type application in assignment")
		}
		err = e.captureIndices(target, n.Indices(), env, insert)
	default:
		return unsupported(step, "unsupported assignment path")
	}
	if err != nil {
		return err
	}
	if !types.Equal(target.old.typ, e.nodeType(step)) {
		return unsupported(step, "assignment path type mismatch")
	}
	return nil
}

func (e *encoder) captureField(target *updateTarget, n *ast.FieldExpression) error {
	p := target.old
	if p.typ.Kind() == types.Never {
		return nil
	}
	if p.typ.Kind() != types.Struct || p.typ.IsModuleNamespace() {
		return unsupported(n, "assignment requires a record field")
	}
	pos, t, ok := p.typ.FieldIndex(n.Name.Literal)
	if !ok {
		return unsupported(n, "unknown assignment field")
	}
	target.slots = append(target.slots, valueSlot{parent: p, field: pos})
	target.old = term{e.layouts[p.typ.ID()].field(0, pos, p.value), "true", t}
	return nil
}

func (e *encoder) captureIndices(target *updateTarget, indices []ast.Expression, env bindings, insert bool) error {
	for i, node := range indices {
		if err := e.charge(); err != nil {
			return err
		}
		if denseSubscript(target.old.typ) {
			return e.captureDense(target, indices[i:], env)
		}
		key, err := e.expression(node, env)
		if err != nil {
			return err
		}
		last := insert && i == len(indices)-1
		if err = e.captureSlot(target, node, key, last); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) captureSlot(target *updateTarget, n ast.Node, key term, insert bool) error {
	p := target.old
	if p.typ.Kind() == types.Never || key.typ.Kind() == types.Never {
		target.old = term{"true", "false", types.NeverType}
		return nil
	}
	switch p.typ.Kind() {
	case types.HashMap:
		return e.captureEntry(target, n, key, insert)
	case types.Array:
		if !types.Equal(key.typ, types.I64) {
			return unsupported(n, "array coordinates must be i64")
		}
		pos, inside := position(app("seq.len", p.value), key.value)
		pos = e.define("Int", pos)
		e.requireNormal(inside)
		target.slots = append(target.slots, valueSlot{parent: p, position: pos})
		target.old = term{app("seq.nth", p.value, pos), "true", p.typ.Arguments()[0]}
		return nil
	default:
		return unsupported(n, "unsupported indexed assignment container")
	}
}

func (e *encoder) captureEntry(target *updateTarget, n ast.Node, key term, insert bool) error {
	p := target.old
	args := p.typ.Arguments()
	if !types.Equal(args[0], key.typ) {
		return unsupported(n, "HashMap key type mismatch")
	}
	opt := e.mapOption(p.typ)
	entry := e.define(e.sort(e.mapOptionType(p.typ)), e.layouts[p.typ.ID()].mapRead(p.value, key.value))
	// A missing intermediate key faults before a later coordinate can exit.
	if !insert {
		e.requireNormal(opt.test(1, entry))
	}
	target.slots = append(target.slots, valueSlot{parent: p, position: key.value})
	target.old = term{opt.field(1, 0, entry), "true", args[1]}
	return nil
}

func (e *encoder) captureDense(target *updateTarget, indices []ast.Expression, env bindings) error {
	p := target.old
	address, err := e.directAddress(p, indices, env)
	if err != nil {
		return err
	}
	e.requireNormal(address.present)
	target.slots = append(target.slots, valueSlot{parent: p, position: address.offset})
	target.old = term{address.item(), "true", p.typ.Arguments()[0]}
	if address.exits {
		target.old = term{"true", "false", types.NeverType}
	}
	return nil
}
