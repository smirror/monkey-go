package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
)

func (m *machine) genericStep(inst bytecode.Instruction) *object.Error {
	switch inst.Op {
	case bytecode.BindOwner:
		return m.bindOwner(inst.Arg)
	case bytecode.ResolveGeneric:
		return m.resolveGeneric(inst.Arg)
	case bytecode.MakeTemplate:
		return m.makeTemplate(inst.Arg)
	default:
		return m.specialize(inst.Arg)
	}
}

func (m *machine) templateValue() (*compiledClosure, *object.Error) {
	if len(m.stack) == 0 {
		return nil, invalid("missing generic value")
	}
	fn, ok := m.stack[len(m.stack)-1].(*compiledClosure)
	if !ok || fn == nil {
		return nil, invalid("expected generic closure")
	}
	if fn.origin != nil {
		return nil, invalid("closure is already specialized")
	}
	if fn.template == 0 || uint64(fn.template) > uint64(len(m.program.Templates)) {
		return nil, invalid("invalid generic closure")
	}
	return fn, nil
}

func (m *machine) bindOwner(index uint32) *object.Error {
	parent, err := m.templateValue()
	if err != nil {
		return err
	}
	t := m.program.Templates[index]
	if parent.template != t.Parent {
		return invalid("generic owner template mismatch")
	}
	m.stack[len(m.stack)-1] = &compiledClosure{template: index + 1, identity: parent, captures: parent.captures, signature: t.Signature, display: parent.display}
	return nil
}

func (m *machine) resolveGeneric(index uint32) *object.Error {
	fn, err := m.templateValue()
	if err != nil {
		return err
	}
	instance, ok := m.program.Templates[fn.template-1].Instances[m.program.TypeTargets[index].ID()]
	if !ok {
		return invalid("missing checked generic specialization")
	}
	return m.specialize(instance)
}
