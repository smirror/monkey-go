package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/consteval"
	"monkey-go/src/literalfit"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) constantDeclaration(node *ast.LetStatement, ret *returns) *types.Type {
	if node.Mutable {
		c.errorAt(node.Span(), "const binding cannot be mutable")
		return nil
	}
	lookup := func(name *ast.Identifier) ast.Expression {
		id := c.result.Analysis.References[name].Binding
		return c.constants[id]
	}
	if failure := consteval.Validate(node.Value, lookup); failure != nil {
		c.errorAt(failure.Span, "%s", failure.Message)
		return nil
	}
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
	if !types.Concrete(actual) {
		c.errorAt(node.Span(), "cannot infer const type; provide an annotation")
		return nil
	}
	// The existing constant folder has no nominal value representation.
	// Reject rather than folding a nominal literal as its primitive base.
	if containsDefined(actual){
		c.errorAt(node.Span(),"defined types in const values are not supported yet")
		return nil
	}
	folded, failure := consteval.Fold(node.Value, lookup, func(expr ast.Expression) ast.Expression {
		return literalfit.Materialize(expr,c.solver.Resolve(c.nodes[expr]))
	})
	if failure != nil {
		c.errorAt(failure.Span, "constant evaluation: %s", failure.Message)
		return nil
	}
	c.bind(node.Name, actual)
	c.constants[c.binding(node.Name)] = folded
	return actual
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
	if value, ok := l.result.ConstantInitializer(node); ok {
		out.Constant = false
		out.Token.Type = token.LET
		out.Token.Literal = "let"
		out.Value = value
	}
	return &out
}

func containsDefined(t *types.Type)bool{
	if t.Kind()==types.Defined{return true}
	if t==nil{return false}
	for _,a:=range t.Arguments(){if containsDefined(a){return true}}
	for _,p:=range t.Parameters(){if containsDefined(p.Type){return true}}
	return false
}
