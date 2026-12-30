package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

type callableHeader struct {
	typeParams []*ast.TypeExpression
	params     []*ast.Identifier
	result     *ast.TypeExpression
}

func (p *Parser) parseCallableHeader(kind token.TokenType) (callableHeader, bool) {
	var header callableHeader
	typeParams, ok := p.parseOptionalGenericParameters(kind)
	if !ok {
		return header, false
	}
	header.typeParams = typeParams
	if !p.expectPeek(token.LPAREN) {
		return header, false
	}
	header.params = p.parseFunctionParameters(kind)
	if !p.curTokenIs(token.RPAREN) {
		return header, false
	}
	header.result, ok = p.parseOptionalResultType(kind)
	return header, ok
}

func (p *Parser) parseOptionalGenericParameters(kind token.TokenType) ([]*ast.TypeExpression, bool) {
	if kind == token.FUNCTION && p.peekTokenIs(token.LBRACKET) {
		p.legacyGeneric()
		return nil, false
	}
	if kind == token.FUNCTION && p.peekTokenIs(token.LT) {
		return p.parseGenericParameterNames()
	}
	return nil, true
}

func (p *Parser) parseOptionalResultType(kind token.TokenType) (*ast.TypeExpression, bool) {
	if kind != token.FUNCTION || !p.peekTokenIs(token.ARROW) {
		return nil, true
	}
	p.nextToken()
	p.nextToken()
	result := p.parseType()
	return result, result != nil
}

type bodyKind uint8

const (
	nonFunctionBody bodyKind = iota
	functionBody
	deferBody
)

// A callable definition cannot inherit an outer loop's control targets.
func (p *Parser) parseCallableBody(kind bodyKind) *ast.BlockStatement {
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	enclosingKind, enclosingDepth, enclosingLabels := p.bodyKind, p.loopDepth, p.loopLabels
	p.bodyKind, p.loopDepth, p.loopLabels = kind, 0, nil
	body := p.parseBlockStatement()
	p.bodyKind, p.loopDepth, p.loopLabels = enclosingKind, enclosingDepth, enclosingLabels
	return body
}
