package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// [label:] for [mut] binder-or-product-pattern in iterable { ... }.
func (p *Parser) parseForStatement(label ast.LoopLabel) ast.Statement {
	forToken := p.curToken
	if p.peekTokenIs(token.LPAREN) {
		p.nextToken()
	} else if !p.expectPeek(token.IDENT) {
		return nil
	}
	return p.parseForInStatement(forToken, label)
}

func (p *Parser) parseForInStatement(forToken token.Token, label ast.LoopLabel) ast.Statement {
	mutable := p.consumeLetMut()
	var variable *ast.Identifier
	var pattern *ast.Pattern
	if p.curTokenIs(token.LPAREN) || p.structPatternStart() {
		pattern = p.parseProductBindingPattern("for-in")
		if pattern == nil {
			return nil
		}
	} else {
		if !p.curTokenIs(token.IDENT) {
			p.addError("for-in requires a binding or an irrefutable product pattern", p.curToken)
			return nil
		}
		variable = identifier(p.curToken)
		variable.Mutable = mutable
	}
	if !p.expectPeek(token.IN) {
		return nil
	}
	p.nextToken() // First token of the iterable expression.

	iterable := p.parseBlockHeader()
	if iterable == nil {
		return nil
	}
	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	return &ast.ForInStatement{
		Token:    forToken,
		Label:    label,
		Variable: variable,
		Pattern: pattern,
		PatternMutable: pattern != nil && mutable,
		Iterable: iterable,
		Body:     p.parseLoopBody(label),
	}
}

// A while condition is an ordinary expression; parentheses are optional.
func (p *Parser) parseWhileStatement(label ast.LoopLabel) ast.Statement {
	stmt := &ast.WhileStatement{Token: p.curToken, Label: label}
	p.nextToken()
	stmt.Condition = p.parseBlockHeader()
	if stmt.Condition == nil || !p.expectPeek(token.LBRACE) {
		return nil
	}
	stmt.Body = p.parseLoopBody(label)
	return stmt
}

func (p *Parser) parseLoopBody(label ast.LoopLabel) *ast.BlockStatement {
	saved := p.loopLabels
	if label.Present() {
		p.loopLabels = append(p.loopLabels, label)
	}
	p.loopDepth++
	defer func() {
		p.loopDepth--
		p.loopLabels = saved
	}()
	body := p.parseBlockStatement()
	// Loop statements, like other statements, allow a trailing semicolon.
	if p.curTokenIs(token.RBRACE) && p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return body
}

func (p *Parser) parseLoopControlStatement() ast.Statement {
	keyword := p.curToken
	if p.loopDepth == 0 {
		p.addError(keyword.Literal+" outside loop", keyword)
	}
	label := p.parseControlLabel()
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	} else if !p.loopControlEndsHere() {
		p.addError(fmt.Sprintf("%s does not take a value", keyword.Literal), p.peekToken)
	}
	if keyword.Type == token.BREAK {
		return &ast.BreakStatement{Token: keyword, Label: label}
	}
	return &ast.ContinueStatement{Token: keyword, Label: label}
}

func (p *Parser) loopControlEndsHere() bool {
	return p.peekTokenIs(token.RBRACE) || p.peekTokenIs(token.EOF) ||
		p.peekToken.Span.Start.Line > p.curToken.Span.End.Line
}
