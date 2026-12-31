package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *compiler) fieldWithType(field *ast.FieldExpression, typ *types.Type) {
	if c.associatedField(field, typ) {
		return
	}
	layout := c.nodeType(field.Left)
	if !layout.IsModuleNamespace() {
		c.fail(field, "compiled explicit specialization requires a checked module member")
		return
	}
	if !c.moduleField(field, layout, typ) {
		c.fail(field, "compiled module member is unavailable")
	}
}

func (c *compiler) moduleField(field *ast.FieldExpression, layout, typ *types.Type) bool {
	unit := c.modules[layout.ID()]
	if unit == nil {
		return false
	}
	_, exported, ok := layout.FieldIndex(field.Name.Literal)
	if !ok {
		return false
	}
	if len(c.program.Records) >= bytecode.MaxSlots {
		c.fail(field, "record plan limit exceeded")
		return true
	}
	index := uint32(len(c.program.Records))
	c.program.Records = append(c.program.Records, bytecode.RecordPlan{Layout: layout, Fields: []string{field.Name.Literal}})
	c.expression(field.Left)
	c.emit(bytecode.RecordField, index, field.Span())
	if exported.Kind() == types.Quantified {
		template := unit.templates[unit.exports[field.Name.Literal]]
		if template.fn != nil {
			c.emitTemplateSpecialization(template, typ, field)
		} else if typ.Kind() == types.Function {
			c.resolveGeneric(exported, typ, field)
		}
	}
	return true
}

func (c *compiler) associatedField(field *ast.FieldExpression, typ *types.Type) bool {
	id, owner := c.checked.AssociatedReference(field)
	if id != 0 {
		target, ok := c.localAssociatedTarget(id)
		if !ok {
			c.fail(field, "checked associated member is unavailable")
			return true
		}
		c.emitCallableTarget(target, typ, field)
		return true
	}
	if owner != "" {
		target, ok := c.importedAssociatedTarget(owner, field.Name.Literal)
		if !ok {
			c.fail(field, "checked imported associated member is unavailable")
			return true
		}
		c.emitCallableTarget(target, typ, field)
		return true
	}
	return false
}

func (c *compiler) localAssociatedTarget(id semantic.BindingID) (callableTarget, bool) {
	if slot, ok := c.slots[id]; ok {
		return callableTarget{slot: slot, op: bytecode.Load, template: c.genericTemplates[id]}, true
	}
	// Associated members are immutable root declarations. Semantic type
	// member qualification does not necessarily introduce a value capture.
	slots := c.entrySlots
	if unit := c.modules[c.moduleID]; unit != nil {
		slots = unit.slots
	}
	if slot, ok := slots[id]; ok {
		return callableTarget{slot: slot, op: bytecode.LoadRootValue, template: c.genericTemplates[id]}, true
	}
	return callableTarget{}, false
}

func (c *compiler) importedAssociatedTarget(owner types.ID, name string) (callableTarget, bool) {
	for _, unit := range c.modules {
		id := unit.source.Checked.Next.AssociatedBinding(owner, name)
		if slot, ok := unit.slots[id]; id != 0 && ok {
			return callableTarget{slot: slot, op: bytecode.LoadRootValue, template: unit.templates[id]}, true
		}
	}
	return callableTarget{}, false
}
