package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strconv"
)

func (c *checker) methodContract(receiver *types.Type) *types.Interface {
	if receiver.Kind() == types.Dynamic {
		return receiver.DynamicContract()
	}
	if receiver.Constraint() != nil && c.solver.IsRigid(receiver.ID()) {
		return receiver.Constraint()
	}
	return nil
}

func (c *checker) methodValue(field *ast.FieldExpression, receiver *types.Type) *types.Type {
	name := field.Name.Literal
	if contract := c.methodContract(receiver); contract != nil {
		fn, _ := contract.Method(name)
		return fn
	}
	id, imported := c.lookupMethod(receiver, name)
	fn := imported.Signature
	if id != 0 {
		fn = c.solver.Resolve(c.bindings[id])
	} else if fn.Kind() != types.Quantified {
		// Closed exports already omit self.
		return fn
	}
	if fn.Kind() == types.Quantified {
		fn = c.methodInstance(fn, receiver, nil, id, field)
	}
	return boundMethodSignature(fn)
}

// receiver.m becomes match receiver { self => fn(a) { self.m(a) } }.
// Use a private name so a source type named self cannot qualify the call.
func (r *Result) expandMethodValue(node ast.Node) (ast.Node, bool) {
	field, _ := node.(*ast.FieldExpression)
	arity, ok := r.methodValues[field]
	if !ok {
		return node, true
	}
	loc := field.SourceLocation
	scope := ast.NewSyntaxContext()
	name := func(s string) *ast.Identifier {
		tok := token.Token{Type: token.IDENT, Literal: s, Span: field.Span()}
		return &ast.Identifier{SourceLocation: loc, Token: tok, Context: scope, Value: s}
	}
	block := func(expr ast.Expression) *ast.BlockStatement {
		stmt := &ast.ExpressionStatement{SourceLocation: loc, Token: field.Token, Expression: expr}
		return &ast.BlockStatement{SourceLocation: loc, Token: field.Token, Statements: []ast.Statement{stmt}}
	}
	target := *field
	target.Left = name("$receiver")
	fn := &ast.FunctionLiteral{SourceLocation: loc, Token: token.Token{Type: token.FUNCTION, Literal: "fn", Span: field.Span()}}
	call := &ast.CallExpression{SourceLocation: loc, Token: field.Token, Function: &target}
	for i := 0; i < arity; i++ {
		arg := "arg" + strconv.Itoa(i)
		fn.Parameters = append(fn.Parameters, name(arg))
		call.Arguments = append(call.Arguments, name(arg))
	}
	fn.Body = block(call)
	self := name("$receiver")
	pattern := &ast.Pattern{SourceLocation: loc, Token: self.Token, Kind: ast.BindingPattern, Name: self}
	arm := ast.MatchArm{Pattern: pattern, Body: block(fn)}
	return &ast.MatchExpression{SourceLocation: loc, Token: token.Token{Type: token.MATCH, Literal: "match", Span: field.Span()}, Subject: field.Left, Arms: []ast.MatchArm{arm}}, true
}
