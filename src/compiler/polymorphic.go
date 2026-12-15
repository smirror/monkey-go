package compiler

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

type genericDemand struct {
	poly, instance *types.Type
}

// The use may precede the value (including in an earlier REPL submission).
// Join only escaped templates with matching checked quantified signatures.
func (c *compiler) expose(template genericTemplate) {
	for _, old := range c.available {
		if old.index == template.index {
			return
		}
	}
	c.available = append(c.available, template)
	for _, demand := range c.demands {
		c.linkGeneric(template, demand)
	}
}

func (c *compiler) resolveGeneric(poly, instance *types.Type, site ast.Node) {
	if !validTemplateType(poly) || !types.Concrete(instance) {
		c.fail(site, "open generic call")
		return
	}
	c.emit(bytecode.ResolveGeneric, c.typeTarget(instance), site.Span())
	for _, old := range c.demands {
		if types.Equal(old.poly, poly) && types.Equal(old.instance, instance) {
			return
		}
	}
	demand := genericDemand{poly, instance}
	c.demands = append(c.demands, demand)
	for _, template := range c.available {
		c.linkGeneric(template, demand)
	}
}

func (c *compiler) linkGeneric(template genericTemplate, demand genericDemand) {
	if !types.Equal(template.typ, demand.poly) {
		return
	}
	index, ok := c.queueSpecialization(template, demand.instance, nil, template.fn)
	if !ok {
		return
	}
	t := &c.program.Templates[template.index]
	if t.Instances == nil {
		t.Instances = make(map[types.ID]uint32)
	}
	t.Instances[demand.instance.ID()] = index
}

func (c *compiler) exposeMember(template genericTemplate, sig *types.Type, site ast.Node) bool {
	if types.Equal(template.typ, sig) {
		c.expose(template)
		return true
	}
	owner := types.Substitute(c.checked.AssociatedLayout(site), c.substitution)
	for _, old := range c.available {
		t := c.program.Templates[old.index]
		if t.Parent == template.index+1 && types.Equal(t.Owner, owner) {
			c.emit(bytecode.BindOwner, old.index, site.Span())
			return true
		}
	}
	sub, err := types.BindMemberSpecialization(template.typ, sig, owner)
	if err != nil {
		c.fail(site, "%s", err)
		return false
	}
	if len(c.program.Templates) >= bytecode.MaxSlots {
		c.fail(site, "generic template limit exceeded")
		return false
	}
	maps.Copy(sub, template.enclosing)
	parent := template.index
	template.index = uint32(len(c.program.Templates))
	template.typ = sig
	template.enclosing = sub
	c.program.Templates = append(c.program.Templates, bytecode.Template{Captures: c.program.Templates[parent].Captures, Parent: parent + 1, Owner: owner, Signature: sig})
	c.emit(bytecode.BindOwner, template.index, site.Span())
	c.expose(template)
	return true
}
