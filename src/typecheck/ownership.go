package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
)

// Run after inference: a constructor, an unannotated let and a specialized
// call can all acquire their nominal identity from context. Never classify
// types by display name, or unfold a (possibly recursive) layout.
type ownershipCheck struct {
	*checker
	families map[types.ID]string
}

func (c *checker) checkOwnership(previous map[types.ID]string) map[types.ID]string {
	program := c.result.Analysis.Program
	families := c.ownershipFamilies(program, previous)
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
	o.checkFlows(program)
	return families
}

// Share a previous submission's immutable table until a declaration adds
// a new nominal identity. Generic applications share their family's entry.
func (c *checker) ownershipFamilies(program *ast.Program, previous map[types.ID]string) map[types.ID]string {
	var families map[types.ID]string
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
		families[c.structIdentity(n.Name.Literal)] = n.Ownership
	}
	if families == nil {
		return previous
	}
	return families
}

func (c *checker) structIdentity(name string) types.ID {
	if family := c.genericTypes[name]; family != nil {
		return family.ID()
	}
	return c.declaredTypes[name].ID()
}

func (o *ownershipCheck) checkFlows(program *ast.Program) {
	for _, node := range o.order {
		if fn, ok := node.(*ast.FunctionLiteral); ok {
			o.checkFunctionFlow(fn)
		}
	}
	root := o.newFlow()
	root.root = true
	root.statements(program.Statements, discard)
	root.leave(program, 0, "end of submission")
}

// Each function starts with just its own parameters, never the caller's
// live values. This includes closures, methods and global references.
func (o *ownershipCheck) checkFunctionFlow(fn *ast.FunctionLiteral) {
	flow := o.newFlow()
	for _, param := range fn.Parameters {
		flow.bindOwner(param)
	}
	flow.statements(fn.Body.Statements, transfer)
	flow.leave(fn.Body, 0, "function fallthrough")
}

func (o *ownershipCheck) owned(t *types.Type) bool {
	return o.families[t.NominalIdentity()] != ""
}

func (o *ownershipCheck) containsOwner(t *types.Type) bool {
	if t == nil {
		return false
	}
	if o.owned(t) || slices.ContainsFunc(t.Arguments(), o.containsOwner) {
		return true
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
		o.checkParameters(node, t.Parameters())
		t = t.Arguments()[0]
	}
	o.checkPosition(node, t)
	o.checkStorage(node)
	if expr, ok := node.(ast.Expression); ok && o.containsOwner(o.result.dynamicCoercions[expr].source) {
		o.errorAt(node.Span(), "cannot erase ownership by conversion")
	}
}

func (o *ownershipCheck) checkParameters(node ast.Node, params []types.Parameter) {
	for _, p := range params {
		if p.ByName && o.owned(p.Type) {
			o.errorAt(node.Span(), "owned parameter cannot be lazy")
		}
		o.checkPosition(node, p.Type)
	}
}

func (o *ownershipCheck) checkStorage(node ast.Node) {
	switch n := node.(type) {
	case *ast.Identifier:
		o.checkCapture(n)
	case *ast.StructStatement:
		for _, field := range n.Fields {
			o.rejectStorage(field.Type)
		}
	case *ast.EnumStatement:
		o.checkPayloads(n)
	case *ast.TypeStatement:
		o.rejectStorage(n.Target)
	case *ast.IndexExpression:
		o.rejectStoredTypes(n.TypeArguments)
	}
}

// Capture is a lexical property even when the read is unreachable.
func (o *ownershipCheck) checkCapture(n *ast.Identifier) {
	ref := o.result.Analysis.References[n]
	if ref.Access == semantic.CaptureAccess && o.owned(o.bindings[ref.Binding]) {
		o.errorAt(n.Span(), "owned value %s cannot be captured", n.Value)
	}
}

func (o *ownershipCheck) checkPosition(node ast.Node, t *types.Type) {
	if o.owned(t) {
		if slices.ContainsFunc(t.Arguments(), o.containsOwner) {
			o.errorAt(node.Span(), "cannot nest owned types")
		}
		return
	}
	if o.containsOwner(t) {
		o.errorAt(node.Span(), "cannot store an owned value in %s", Display(t))
	}
}

func (o *ownershipCheck) checkPayloads(n *ast.EnumStatement) {
	for _, variant := range n.Variants {
		o.rejectStoredTypes(variant.Payload)
	}
}

func (o *ownershipCheck) rejectStoredTypes(args []*ast.TypeExpression) {
	for _, arg := range args {
		o.rejectStorage(arg)
	}
}

func (o *ownershipCheck) rejectStorage(node ast.Node) {
	if o.containsOwner(o.nodes[node]) {
		o.errorAt(node.Span(), "cannot store or substitute an owned type here")
	}
}
