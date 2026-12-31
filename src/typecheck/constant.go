package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/consteval"
	"monkey-go/src/literalfit"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Check every initializer once under rigid binders, also across REPL inputs.
// Publish its type with the declaration's stable family parameter identities.
func (c *checker) ownerConstant(node *ast.LetStatement, ret *returns, family *types.Nominal) *types.Type {
	defer c.enterTypeParameterScope()()
	params := family.Parameters()
	sub := make(map[types.ID]*types.Type, len(params))
	for _, p := range params {
		name := p.VariableName()
		var rigid *types.Type
		if p.IsNatural() {
			rigid = c.solver.NewRigidNatural(name)
		} else {
			rigid = c.solver.NewRigidVariable(name)
		}
		c.typeNames[name] = rigid
		c.activeRigids[rigid.ID()] = true
		c.generalized[rigid.ID()] = true
		sub[rigid.ID()] = p
	}
	actual := c.constantDeclaration(node, ret)
	if actual != nil {
		c.bindings[c.binding(node.Name)] = types.Substitute(actual, sub)
	}
	return actual
}

func (c *checker) constantDeclaration(node *ast.LetStatement, ret *returns) *types.Type {
	if node.Mutable {
		c.errorAt(node.Span(), "const binding cannot be mutable")
		return nil
	}
	// An incomplete initializer can receive its declared type, but it
	// cannot be validated, folded or published as a constant value.
	if _, hole := node.Value.(*ast.HoleExpression); hole {
		actual := c.expression(node.Value, c.annotation(node.Name.Annotation), ret)
		c.bind(node.Name, actual)
		return actual
	}
	lookup := func(name *ast.Identifier) ast.Expression {
		id := c.result.Analysis.References[name].Binding
		return c.constants[id]
	}
	if failure := consteval.ValidateCandidates(node.Value, lookup, c.constantCast, c.constantMemberCandidate); failure != nil {
		c.errorAt(failure.Span, "%s", failure.Message)
		return nil
	}
	actual := c.constantInitializerType(node, ret)
	if actual == nil {
		return nil
	}
	folded, failure := consteval.FoldReferences(node.Value, lookup, c.materializeConstant, c.checkedConstantConversion, c.checkedConstantMember)
	if failure != nil {
		c.errorAt(failure.Span, "constant evaluation: %s", failure.Message)
		return nil
	}
	c.bind(node.Name, actual)
	c.constants[c.binding(node.Name)] = folded
	return actual
}

func (c *checker) constantInitializerType(node *ast.LetStatement, ret *returns) *types.Type {
	before := len(c.result.Diagnostics)
	expected := c.annotation(node.Name.Annotation)
	actual := c.expression(node.Value, expected, ret)
	if expected != nil {
		actual = expected
	}
	actual = c.solver.Resolve(actual)
	if len(c.result.Diagnostics) != before || actual == nil {
		return nil
	}
	if !c.resolvedConstant(node, actual) {
		c.errorAt(node.Span(), "cannot infer const type; provide an annotation")
		return nil
	}
	return actual
}

func (c *checker) resolvedConstant(node *ast.LetStatement, actual *types.Type) bool {
	if node.AssociatedType != nil {
		return c.inferredGenericSignatureIsClosed(actual)
	}
	return types.Concrete(actual)
}

// ConstantInitializer returns a private copy of the checked, already folded
// value. Neither a host nor a backend can mutate the persistent type state.
func (r *Result) ConstantInitializer(node *ast.LetStatement) (ast.Expression, bool) {
	if !canLower(r) || node == nil || !node.Constant {
		return nil, false
	}
	value := r.constants[r.Analysis.Declarations[node.Name]]
	if value == nil {
		return nil, false
	}
	return ast.Modify(value, func(n ast.Node) ast.Node { return n }).(ast.Expression), true
}

func (l interpreterLowering) constantDeclaration(node *ast.LetStatement) *ast.LetStatement {
	out := *node
	name := *node.Name
	name.Annotation = nil
	out.Name = &name
	out.ResolvedBinding = uint64(l.result.Analysis.Declarations[node.Name])
	out.AssociatedOwner = l.result.associatedOwners[node]
	if value, ok := l.result.ConstantInitializer(node); ok {
		out.Constant = false
		out.Token.Type = token.LET
		out.Token.Literal = "let"
		out.Value = value
	}
	return &out
}

func (c *checker) materializeConstant(expr ast.Expression) ast.Expression {
	t := c.solver.Resolve(c.nodes[expr])
	if fitsDefinedLiteral(expr, t) {
		return lowerDefinedLiteral(expr, t)
	}
	return literalfit.Materialize(expr, t)
}

func (c *checker) constantCast(n *ast.CallExpression) bool {
	if n.ConversionTarget != nil {
		return types.ConversionTarget(n.ConversionTarget)
	}
	if name, ok := n.Function.(*ast.Identifier); ok && name.Value == "underlying" {
		return c.result.Analysis.TypeCalls[n] // exclude shadowing value bindings
	}
	return types.ConversionTarget(c.constantConversionCandidate(n))
}

// Only resolved type calls and their prelude equivalents are candidates.
// Folding still requires an actual defined-type boundary, not formatting
// or a general call to a function with the same name.
func (c *checker) constantConversionCandidate(n *ast.CallExpression) *types.Type {
	if name, ok := n.Function.(*ast.Identifier); ok && c.result.Analysis.TypeCalls[n] {
		return c.conversionTypeNamed(name.Value)
	}
	if target := conversionTarget(c.builtinName(n.Function)); target != nil {
		return target
	}
	return c.moduleConstantConversionCandidate(n)
}

func (c *checker) moduleConstantConversionCandidate(n *ast.CallExpression) *types.Type {
	field, ok := n.Function.(*ast.FieldExpression)
	if !ok {
		return nil
	}
	name, ok := field.Left.(*ast.Identifier)
	if !ok {
		return nil
	}
	id := c.result.Analysis.References[name].Binding
	binding := c.result.Analysis.Bindings[id]
	if binding.Mutable || binding.ByName {
		return nil
	}
	namespace := c.solver.Resolve(c.bindings[id])
	entry, ok := namespace.ExportedType(field.Name.Literal)
	if !ok {
		return nil
	}
	return entry.Closed
}

func (c *checker) checkedConstantConversion(n *ast.CallExpression) *types.Type {
	if len(n.Arguments) != 1 {
		return nil
	}
	target := conversionTarget(c.builtinName(n.Function))
	if c.result.Analysis.TypeCalls[n] {
		target = c.solver.Resolve(c.nodes[n.Function])
	}
	if target == nil {
		return nil
	}
	input := c.solver.Resolve(c.nodes[n.Arguments[0]])
	if target.Kind() != types.Defined && input.Kind() != types.Defined {
		return nil
	}
	return target
}

// Authorize static constant candidates before typing, then use the exact
// checked resolution during folding. No runtime receiver is evaluated.
func (c *checker) constantMemberCandidate(field *ast.FieldExpression) ast.Expression {
	if owner, qualifier := ast.ModuleTypeQualifier(field); qualifier != nil {
		return c.qualifiedConstantCandidate(owner, qualifier, field.Name.Literal)
	}
	if !c.result.Analysis.TypeMembers[field] {
		return nil
	}
	qualifier := ast.TypeQualifier(field)
	if qualifier == nil {
		return nil
	}
	owner := c.localConstantOwner(qualifier.Token.Literal)
	if owner == "" {
		return nil
	}
	if value := c.constants[c.associated[methodKey{owner, field.Name.Literal}]]; value != nil {
		return value
	}
	for _, namespace := range c.moduleImports {
		if value := c.publicConstant(namespace, owner, field.Name.Literal); value != nil {
			return value
		}
	}
	return nil
}

func (c *checker) checkedConstantMember(field *ast.FieldExpression) ast.Expression {
	if id := c.result.associatedValues[field]; id != 0 {
		return c.constants[id]
	}
	if owner := c.result.importedAssociated[field]; owner != "" && c.importedConstant != nil {
		return c.importedConstant(owner, field.Name.Literal)
	}
	return nil
}

func (c *checker) localConstantOwner(name string) types.ID {
	if family := c.genericTypes[name]; family != nil {
		return family.ID()
	}
	if layout := c.declaredTypes[name]; layout != nil {
		return layout.NominalIdentity()
	}
	return ""
}
