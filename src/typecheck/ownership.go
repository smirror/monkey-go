package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Run after inference: a constructor, an unannotated let and a specialized
// call can all acquire their nominal identity from context. Never classify
// types by display name, or unfold a (possibly recursive) layout.
type ownershipCheck struct {
	*checker
	families map[types.ID]string
}

func (c *checker) checkOwnership(previous map[types.ID]string) map[types.ID]string {
	var families map[types.ID]string
	program := c.result.Analysis.Program
	for _, stmt := range program.Statements {
		n, ok := stmt.(*ast.StructStatement)
		if !ok || n.Ownership == "" {
			continue
		}
		if c.moduleDefinition {
			c.errorAt(n.Span(), "ownership declarations are not supported in modules")
			return nil
		}
		if families == nil {
			families = cloneOrMake(previous)
		}
		name := n.Name.Literal
		if family := c.genericTypes[name]; family != nil {
			families[family.ID()] = n.Ownership
		} else {
			families[c.declaredTypes[name].ID()] = n.Ownership
		}
	}
	if families == nil {
		families = previous
	}
	if len(families) == 0 {
		return nil
	}
	o := &ownershipCheck{checker: c, families: families}
	for _, node := range c.order {
		o.checkShape(node)
		if len(c.result.Diagnostics) != 0 {
			return nil
		}
	}
	// Each function starts with just its own parameters, never the caller's
	// live values. This includes closures, methods and global references.
	for _, node := range c.order {
		if fn, ok := node.(*ast.FunctionLiteral); ok {
			flow := o.newFlow()
			for _, param := range fn.Parameters {
				flow.bindOwner(param)
			}
			flow.statements(fn.Body.Statements, transfer)
			flow.leave(fn.Body, 0, "function fallthrough")
		}
	}
	root := o.newFlow()
	root.root = true
	root.statements(program.Statements, discard)
	root.leave(program, 0, "end of submission")
	return families
}

func (o *ownershipCheck) owned(t *types.Type) bool {
	return o.families[t.NominalIdentity()] != ""
}

func (o *ownershipCheck) containsOwner(t *types.Type) bool {
	if t == nil {
		return false
	}
	if o.owned(t) {
		return true
	}
	for _, arg := range t.Arguments() {
		if o.containsOwner(arg) {
			return true
		}
	}
	for _, p := range t.Parameters() {
		if o.containsOwner(p.Type) {
			return true
		}
	}
	return false
}

func unquantified(t *types.Type) *types.Type {
	if t.Kind() == types.Quantified {
		return t.Arguments()[0]
	}
	return t
}

// Only standalone values and direct callable inputs/outputs may own a
// resource. Check field/payload declarations separately from applications:
// e.g. both struct Box { h:H } and a later Box<H> must be rejected.
func (o *ownershipCheck) checkShape(node ast.Node) {
	t := unquantified(o.nodes[node])
	if t.Kind() == types.Function {
		for _, p := range t.Parameters() {
			if p.ByName && o.owned(p.Type) {
				o.errorAt(node.Span(), "owned parameter cannot be lazy")
			}
			o.checkPosition(node, p.Type)
		}
		t = t.Arguments()[0]
	}
	o.checkPosition(node, t)
	switch n := node.(type) {
	case *ast.Identifier:
		// Capture is a lexical property even when the read is unreachable.
		ref := o.result.Analysis.References[n]
		if ref.Access == semantic.CaptureAccess && o.owned(o.bindings[ref.Binding]) {
			o.errorAt(n.Span(), "owned value %s cannot be captured", n.Value)
		}
	case *ast.StructStatement:
		for _, field := range n.Fields {
			o.rejectStorage(field.Type)
		}
	case *ast.EnumStatement:
		for _, v := range n.Variants {
			for _, payload := range v.Payload {
				o.rejectStorage(payload)
			}
		}
	case *ast.TypeStatement:
		o.rejectStorage(n.Target)
	case *ast.IndexExpression:
		for _, arg := range n.TypeArguments {
			o.rejectStorage(arg)
		}
	}
	if expr, ok := node.(ast.Expression); ok && o.containsOwner(o.result.dynamicCoercions[expr].source) {
		o.errorAt(node.Span(), "cannot erase ownership by conversion")
	}
}

func (o *ownershipCheck) checkPosition(node ast.Node, t *types.Type) {
	if t == nil {
		return
	}
	if o.owned(t) {
		for _, arg := range t.Arguments() {
			if o.containsOwner(arg) {
				o.errorAt(node.Span(), "cannot nest owned types")
			}
		}
	} else if o.containsOwner(t) {
		o.errorAt(node.Span(), "cannot store an owned value in %s", Display(t))
	}
}

func (o *ownershipCheck) rejectStorage(node ast.Node) {
	if o.containsOwner(o.nodes[node]) {
		o.errorAt(node.Span(), "cannot store or substitute an owned type here")
	}
}
