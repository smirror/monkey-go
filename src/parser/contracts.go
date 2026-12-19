package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Both names stay ordinary identifiers outside a named function header.
func (p *Parser) parseContract(h callableHeader) *ast.Contract {
	if !p.clauseAhead("requires") && !p.clauseAhead("ensures") {
		return nil
	}
	if !explicitSignature(h) {
		p.addError("contracts require a monomorphic function with explicit result and immutable eager typed parameters", p.peekToken)
	}
	start := p.peekToken.Span
	c := &ast.Contract{}
	if p.clauseAhead("requires") {
		p.nextToken()
		c.Requires = p.conditionBody("requires")
	}
	if p.clauseAhead("ensures") {
		c.Result = p.resultBinder(h)
		c.Ensures = p.conditionBody("ensures")
	}
	if p.peekTokenIs(token.IDENT) {
		p.addError("duplicate, misplaced or unknown clause "+p.peekToken.Literal, p.peekToken)
	}
	p.locate(c, start)
	return c
}

func explicitSignature(header callableHeader) bool {
	if header.result == nil || len(header.typeParams) != 0 {
		return false
	}
	for _, param := range header.params {
		if param.Mutable || param.ByName {
			return false
		}
		if param.Annotation == nil {
			return false
		}
	}
	return true
}

func (p *Parser) clauseAhead(name string) bool {
	return p.peekTokenIs(token.IDENT) && p.peekToken.Literal == name
}

func (p *Parser) resultBinder(h callableHeader) *ast.Identifier {
	p.nextToken()
	if !p.expectPeek(token.LPAREN) || !p.expectPeek(token.IDENT) {
		p.addError("expected ensures(result) binder", p.curToken)
		return nil
	}
	result := identifier(p.curToken)
	for _, param := range h.params {
		if param.Value == result.Value {
			p.addError("result shadows argument "+param.Value, p.curToken)
		}
	}
	if !p.expectPeek(token.RPAREN) {
		p.addError("expected a single result binder", p.curToken)
	}
	return result
}

func (p *Parser) conditionBody(name string) *ast.BlockStatement {
	at := p.curToken
	body := p.parseCallableBody()
	if !pureCondition(body) {
		p.addError(name+" expects one pure expression", at)
	}
	return body
}

func pureCondition(block *ast.BlockStatement) bool {
	if block == nil || len(block.Statements) != 1 {
		return false
	}
	expr, ok := block.Statements[0].(*ast.ExpressionStatement)
	return ok && pureFormula(expr.Expression)
}

func pureFormula(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral, *ast.Boolean:
		return true
	case *ast.InfixExpression:
		if token.IsAssignment(n.Operator) {
			return false
		}
		return pureFormula(n.Left) && pureFormula(n.Right)
	case *ast.CallExpression:
		return pureOptionCall(n)
	case *ast.PrefixExpression:
		return pureFormula(n.Right)
	}
	return false
}

func pureOptionCall(n *ast.CallExpression) bool {
	field, ok := n.Function.(*ast.FieldExpression)
	if !ok {
		return false
	}
	if _, ok := field.Left.(*ast.Identifier); !ok {
		return false
	}
	switch field.Name.Literal {
	case "isSome":
		return len(n.Arguments) == 0
	case "unwrapOr":
		return len(n.Arguments) == 1 && pureFormula(n.Arguments[0])
	}
	return false
}
