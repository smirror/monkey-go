package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// A caller outside the checked graph can supply additional implementations.
// Reject open inputs, including dynamic values nested inside another layout.
func (e *encoder) registerInputs(fn function) error {
	e.declaringInputs = true
	defer func() { e.declaringInputs = false }()
	for _, p := range fn.typ.Parameters() {
		if err := e.register(p.Type); err != nil {
			return err
		}
	}
	return nil
}

// Internal packs and checked witnesses form a finite sum of nominal payloads.
func (e *encoder) dynamicVariants(contract *types.Interface) [][]*types.Type {
	seen := make(map[types.ID]bool)
	var variants [][]*types.Type
	for _, w := range e.witnesses {
		t := w.Argument
		if t.NominalIdentity() == "" || !types.Concrete(t) {
			continue
		}
		if !w.Contract.Includes(contract) || seen[t.ID()] {
			continue
		}
		seen[t.ID()] = true
		variants = append(variants, []*types.Type{t})
	}
	return variants
}

func (e *encoder) packedExpression(node ast.Expression, env bindings) (term, error) {
	source, target := e.checked.DynamicCoercion(node)
	if source == nil {
		source, target = e.checked.SequenceCoercion(node)
	}
	if source == nil {
		return e.expressionValue(node, env)
	}
	outer, previous := e.unpacked, e.payloadType
	e.unpacked, e.payloadType = node, types.Substitute(source, e.substitution)
	defer func() { e.unpacked, e.payloadType = outer, previous }()
	value, err := e.expressionValue(node, env)
	if err != nil {
		return term{}, err
	}
	if target.Kind() != types.Dynamic {
		return e.widen(node, value, types.Substitute(target, e.substitution))
	}
	return e.packDynamic(node, value, target)
}

func (e *encoder) packDynamic(node ast.Node, value term, target *types.Type) (term, error) {
	if types.Equal(value.typ, target) {
		return value, nil
	}
	if types.IntrinsicReceiver(value.typ) {
		return term{}, unsupported(node, "builtin dynamic packing is unsupported")
	}
	if err := e.register(target); err != nil {
		return term{}, unsupported(node, err.Error())
	}
	l := e.layouts[target.ID()]
	for i, fields := range l.variants {
		if types.Equal(fields[0], value.typ) {
			return e.result(target, l.construct(i, []string{value.value}), value.safe), nil
		}
	}
	return term{}, unsupported(node, "missing checked dynamic payload")
}

func (e *encoder) dynamicCall(n *ast.CallExpression, contract *types.Interface, args []term) (term, error) {
	receiver := args[0]
	l := e.layouts[receiver.typ.ID()]
	result := e.nodeType(n)
	value, safe := e.placeholder(result), "false"
	for i, fields := range l.variants {
		fn, err := e.constraintWitness(n, contract, fields[0])
		if err != nil {
			return term{}, err
		}
		args[0] = term{l.field(i, 0, receiver.value), "true", fields[0]}
		branch, err := e.invokeMethod(n, fn, args)
		if err != nil {
			return term{}, err
		}
		selected := l.test(i, receiver.value)
		value = e.define(e.sort(result), app("ite", selected, branch.value, value))
		safe = e.define("Bool", app("ite", selected, branch.safe, safe))
	}
	return e.result(result, value, all(receiver.safe, safe)), nil
}
