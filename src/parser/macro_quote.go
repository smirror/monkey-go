package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseMacroLiteral() ast.Expression {
	return p.parseMacroTemplate(p.curToken)
}

func (p *Parser) parseMacroTemplate(open token.Token) ast.Expression {
	header, ok := p.parseCallableHeader(token.MACRO)
	if !ok {
		return nil
	}
	quoted := p.peekTokenIs(token.IDENT) && p.peekToken.Literal == "quote"
	if quoted {
		p.nextToken()
	}
	body := p.parseCallableBody(nonFunctionBody)
	if body == nil {
		return nil
	}
	if quoted && len(p.errors) == 0 {
		body = p.lowerQuote(header.params, body)
	}
	return &ast.MacroLiteral{Token: open, Parameters: header.params, Body: body}
}

// Only the parameters and explicit splices share this context. A same-named
// local or free variable therefore cannot shadow or implicitly splice a parameter.
func (p *Parser) lowerQuote(params []*ast.Identifier, body *ast.BlockStatement) *ast.BlockStatement {
	context := ast.NewSyntaxContext()
	names := p.quoteParameters(params, context)
	if names == nil {
		return body
	}
	return ast.Rewrite(body, func(n ast.Node) (ast.Node, bool) {
		switch v := n.(type) {
		case *ast.MacroLiteral:
			p.addError("cannot nest a macro definition in quote", v.Token)
			return n, false
		case *ast.CallExpression:
			name, ok := v.Function.(*ast.Identifier)
			if ok && name.Value == "unquote" {
				return p.spliceParameter(v, names, context), false
			}
		}
		return n, true
	}).(*ast.BlockStatement)
}

func (p *Parser) quoteParameters(params []*ast.Identifier, context *ast.SyntaxContext) map[string]bool {
	names := make(map[string]bool, len(params))
	for _, param := range params {
		if param.IdentifierParameter {
			p.addError("quote accepts expression parameters only", param.Token)
			return nil
		}
		param.Context = context
		names[param.Value] = true
	}
	return names
}

func (p *Parser) spliceParameter(call *ast.CallExpression, names map[string]bool, context *ast.SyntaxContext) ast.Expression {
	if len(call.Arguments) == 1 {
		if param, ok := call.Arguments[0].(*ast.Identifier); ok && names[param.Value] {
			splice := *param
			splice.Context = context
			ast.SetSpan(&splice, call.Span())
			return &splice
		}
	}
	p.addError("unquote expects one macro parameter", token.Token{Span: call.Span()})
	return call
}
