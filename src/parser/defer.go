package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) deferStart() bool {
	if !p.curTokenIs(token.IDENT) || p.curToken.Literal != "defer" {
		return false
	}
	switch p.peekToken.Type {
	case token.LPAREN:
		// defer(x) and defer (x) are ordinary calls. A separated,
		// parenthesized callee followed by arguments is a registration.
		return p.curToken.Span.End.Offset < p.peekToken.Span.Start.Offset && p.groupedDeferCallee()
	case token.RETURN, token.BREAK, token.CONTINUE, token.LET:
		return true
	}
	// Keep assignments, indexing, method calls and other uses of the name.
	_, suffix := precedences[p.peekToken.Type]
	return !suffix && prefixParseFn(p.peekToken.Type) != nil
}

func (p *Parser) groupedDeferCallee() bool {
	look := *p.l // positioned just after the opening parenthesis
	for depth := 1; depth > 0; {
		switch look.NextToken().Type {
		case token.LPAREN:
			depth++
		case token.RPAREN:
			depth--
		case token.EOF, token.ILLEGAL:
			return false
		}
	}
	return look.NextToken().Type == token.LPAREN
}

func (p *Parser) parseDeferStatement() ast.Statement {
	keyword := p.curToken
	if p.bodyKind == nonFunctionBody {
		p.addError("defer is only allowed inside a function", keyword)
	}
	stmt := &ast.ExpressionStatement{Token: keyword, Deferred: true}
	if p.peekTokenIs(token.LBRACE) {
		stmt.Expression = p.parseDeferBlock()
		return stmt
	}
	at := p.peekToken
	if prefixParseFn(at.Type) == nil {
		p.addError("defer requires a call or block", at)
		return nil
	}
	p.nextToken()
	value := p.parseStatementValue()
	switch expr := value.(type) {
	case nil:
		return nil
	case *ast.CallExpression:
		stmt.Expression = expr
		return stmt
	case *ast.PropagateExpression:
		at = expr.Token
	case *ast.InfixExpression:
		at = expr.Token
	}
	p.addError("defer requires a call or block", at)
	return nil
}

func (p *Parser) parseDeferBlock() *ast.CallExpression {
	body := p.parseCallableBody(deferBody)
	fn := &ast.FunctionLiteral{Token: body.Token, DeferBody: true, Body: body}
	ast.SetSpan(fn, body.Span())
	call := &ast.CallExpression{Token: body.Token, Function: fn}
	ast.SetSpan(call, body.Span())
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return call
}
