package compiler

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

type genericTemplate struct {
	checked   *typecheck.Result
	moduleID  types.ID
	index     uint32
	fn        *ast.FunctionLiteral
	typ       *types.Type
	frame     semantic.FrameID
	captures  []semantic.BindingID
	enclosing map[types.ID]*types.Type
}
type genericInstance struct {
	template  uint32
	signature types.ID
}

func (c *compiler) nodeType(n ast.Node) *types.Type {
	if n == c.unpacked {
		return c.unpackedType
	}
	t := c.checked.Analysis.Types[n]
	if len(c.substitution) == 0 {
		return t
	}
	return types.Substitute(t, c.substitution)
}

// Keep the template's closure at its declaration site. The concrete
// bytecode regions are created on demand from checked signatures, not
// runtime arguments. The original lexical cells are shared by instances.
func (c *compiler) declareTemplate(node *ast.LetStatement, fn *ast.FunctionLiteral) {
	id := c.checked.Analysis.Declarations[node.Name]
	if c.frame != 0 || node.Mutable {
		id = 0
	}
	c.declareGenericTemplate(node, fn, id)
}

func (c *compiler) declareGenericTemplate(node ast.Node, fn *ast.FunctionLiteral, id semantic.BindingID) {
	typ := types.Substitute(c.checked.FunctionTemplate(fn), c.substitution)
	frameID := c.checked.Analysis.Functions[fn]
	frame := c.checked.Analysis.Frames[frameID]
	if frame == nil || !validTemplateType(typ) {
		c.fail(node, "invalid compiled generic template")
		return
	}
	if len(c.program.Templates) >= bytecode.MaxSlots {
		c.fail(node, "generic template limit exceeded")
		return
	}
	captures := slices.Sorted(maps.Keys(frame.Captures))
	sources := make([]uint32, 0, len(captures))
	for _, binding := range captures {
		slot, ok := c.slots[binding]
		if !ok {
			c.fail(node, "captured generic binding is not available")
			return
		}
		sources = append(sources, slot)
	}
	index := uint32(len(c.program.Templates))
	c.program.Templates = append(c.program.Templates, bytecode.Template{Captures: sources, Signature: typ, Display: c.checked.FunctionDisplay(fn)})
	template := genericTemplate{checked: c.checked, moduleID: c.moduleID, index: index, fn: fn, typ: typ, frame: frameID, captures: captures, enclosing: c.substitution}
	c.emit(bytecode.MakeTemplate, index, node.Span())
	if id == 0 {
		c.expose(template)
		return
	}
	if c.genericTemplates == nil {
		c.genericTemplates = make(map[semantic.BindingID]genericTemplate)
	}
	c.genericTemplates[id] = template
}

func (c *compiler) loadIdentifier(name *ast.Identifier, typ *types.Type) {
	binding := c.checked.Analysis.Bindings[c.checked.Analysis.References[name].Binding]
	if binding.Kind == semantic.BuiltinBinding {
		operand, ok := bytecode.BuiltinOperand(binding.Symbol.Name)
		if !ok || !concreteCallable(typ) {
			c.fail(name, "unsupported compiled builtin %s", name.Value)
			return
		}
		c.emit(bytecode.BuiltinValue, operand, name.Span())
		return
	}
	slot, ok := c.slot(name)
	if !ok {
		return
	}
	id := c.checked.Analysis.References[name].Binding
	c.emit(bytecode.Load, slot, name.Span())
	if template, exists := c.genericTemplates[id]; exists {
		c.emitTemplateSpecialization(template, typ, name)
		return
	}
	poly := types.Substitute(c.checked.Analysis.BindingTypes[id], c.substitution)
	if poly.Kind() == types.Quantified && typ.Kind() == types.Function {
		c.resolveGeneric(poly, typ, name)
	}
}

func (c *compiler) specialization(template genericTemplate, instance *types.Type, site ast.Node) (uint32, bool) {
	owner := types.Substitute(c.checked.AssociatedLayout(site), c.substitution)
	return c.queueSpecialization(template, instance, owner, site)
}

func (c *compiler) queueSpecialization(template genericTemplate, instance, owner *types.Type, site ast.Node) (uint32, bool) {
	key := genericInstance{template.index, types.SpecializationKey(instance, owner)}
	if index, ok := c.instances[key]; ok {
		return index, true
	}
	sub, err := types.BindMemberSpecialization(template.typ, instance, owner)
	if err != nil {
		c.fail(site, "%s", err)
		return 0, false
	}
	maps.Copy(sub, template.enclosing)
	if len(c.queued) >= bytecode.MaxSlots {
		c.fail(site, "generic specialization limit exceeded")
		return 0, false
	}
	index := uint32(len(c.queued))
	if c.instances == nil {
		c.instances = make(map[genericInstance]uint32)
	}
	// Reserve the instance before its body is lowered, so same-instance
	// recursion reuses this region instead of expanding indefinitely.
	c.instances[key] = index
	fn := template.fn
	q := queuedFunction{checked: template.checked, moduleID: template.moduleID, node: fn, frame: template.frame, params: fn.Parameters, captures: template.captures, body: fn.Body, substitution: sub}
	c.queued = append(c.queued, q)
	c.program.Functions = append(c.program.Functions, bytecode.Function{
		Signature: instance,
		Arity:     uint32(len(fn.Parameters)), Captures: c.program.Templates[template.index].Captures,
		ByName: byNameParameters(fn.Parameters), Template: template.index + 1,
	})
	return index, true
}

func validTemplateType(typ *types.Type) bool {
	return typ.Kind() == types.Quantified && types.Concrete(typ)
}
