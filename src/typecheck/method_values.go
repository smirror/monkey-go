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

func (c *checker) selectMethod(field *ast.FieldExpression, receiver *types.Type) *types.Type {
	fn := c.methodValue(field, receiver)
	if fn == nil {
		return nil
	}
	if c.result.methodValues == nil {
		c.result.methodValues = make(map[*ast.FieldExpression]*types.Type)
	}
	c.result.methodValues[field] = fn
	return fn
}

func (c *checker) methodValue(field *ast.FieldExpression, receiver *types.Type) *types.Type {
	name := field.Name.Literal
	if contract := c.methodContract(receiver); contract != nil {
		fn, ok := contract.Method(name)
		if !ok {
			c.errorAt(field.Name.Span, "unknown field %s on %s", name, Display(receiver))
		}
		return fn
	}
	id, imported := c.lookupMethod(receiver, name)
	fn := imported.Signature
	if id != 0 {
		fn = c.solver.Resolve(c.bindings[id])
	} else if fn == nil {
		c.needShape(receiver)
		c.errorAt(field.Name.Span, "unknown field %s on %s", name, Display(receiver))
		return nil
	} else if fn.Kind() != types.Quantified {
		// Closed exports already omit self.
		return fn
	}
	if fn.Kind() != types.Quantified {
		return boundMethodSignature(fn)
	}
	if _, active := c.activeGenericCalls[id]; active {
		c.errorAt(field.Span(), "recursive generic methods must be called directly")
		return nil
	}
	return c.bindMethodReceiver(field, fn, receiver)
}

// Only owner arguments are fixed at selection. Calls instantiate the remaining
// binders independently, just as for a generic associated function.
func (c *checker) bindMethodReceiver(field *ast.FieldExpression, fn, receiver *types.Type) *types.Type {
	sub, ok := types.ReceiverArguments(types.MethodReceiver(fn), receiver)
	if !ok {
		return nil
	}
	body := fn.Arguments()[0]
	c.addConstraintObligations(types.FreeVariables(body), sub, field.Span())
	bound := boundMethodSignature(types.Substitute(body, sub))
	locals := methodLocals(fn, sub)
	if len(locals) == 0 {
		return bound
	}
	value, err := types.Quantify(locals, bound)
	if err != nil {
		c.errorAt(field.Span(), "cannot bind generic method: %s", err)
	}
	return value
}

type methodExpansion struct {
	values map[*ast.FieldExpression]*types.Type
	bounds map[*ast.TypeExpression]methodBound
}

// Interface identities are local to each checking pass. Recover the original
// bound through the selected method, including private module contracts.
type methodBound struct {
	target  *ast.FieldExpression
	fromEnd int
}

func (b methodBound) resolve(c *checker) *types.Interface {
	receiver := c.read(b.target.Left.(*ast.Identifier))
	id, imported := c.lookupMethod(receiver, b.target.Name.Literal)
	fn := imported.Signature
	if id != 0 {
		fn = c.solver.Resolve(c.bindings[id])
	}
	if fn.Kind() == types.Quantified {
		vars := fn.BoundVariables()
		if len(vars) >= b.fromEnd {
			return vars[len(vars)-b.fromEnd].Constraint()
		}
	}
	c.errorAt(b.target.Span(), "cannot resolve bound method constraint")
	return nil
}

// receiver.m becomes match receiver { self => fn(a) { self.m(a) } }.
// Use a private name so a source type named self cannot qualify the call.
func (e methodExpansion) rewrite(node ast.Node) (ast.Node, bool) {
	field, _ := node.(*ast.FieldExpression)
	signature, ok := e.values[field]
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
	if signature.Kind() == types.Quantified {
		call.Function = e.genericTarget(&target, fn, signature.BoundVariables())
		signature = signature.Arguments()[0]
	}
	for i := range signature.Parameters() {
		arg := "arg" + strconv.Itoa(i)
		fn.Parameters = append(fn.Parameters, name(arg))
		call.Arguments = append(call.Arguments, name(arg))
	}
	fn.Body = block(call)
	self := name("$receiver")
	pattern := &ast.Pattern{SourceLocation: loc, Token: self.Token, Kind: ast.BindingPattern, Name: self}
	arm := ast.MatchArm{Pattern: pattern, Body: block(fn)}
	subject := ast.Rewrite(field.Left, e.rewrite).(ast.Expression)
	return &ast.MatchExpression{SourceLocation: loc, Token: token.Token{Type: token.MATCH, Literal: "match", Span: field.Span()}, Subject: subject, Arms: []ast.MatchArm{arm}}, false
}

func (e methodExpansion) genericTarget(target *ast.FieldExpression, fn *ast.FunctionLiteral, vars []*types.Type) *ast.IndexExpression {
	index := &ast.IndexExpression{SourceLocation: target.SourceLocation, Token: target.Token, Left: target}
	for i, v := range vars {
		tok := token.Token{Type: token.IDENT, Literal: v.VariableName(), Span: target.Span()}
		param := &ast.TypeExpression{SourceLocation: target.SourceLocation, Token: tok, Form: ast.NamedType}
		e.bounds[param] = methodBound{target, len(vars) - i}
		fn.TypeParameters = append(fn.TypeParameters, param)
		arg := *param
		index.TypeArguments = append(index.TypeArguments, &arg)
	}
	return index
}
