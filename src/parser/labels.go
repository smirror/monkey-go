package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseLabeledLoop() ast.Statement {
	label := ast.NewLoopLabel(p.curToken)
	if p.findLoopLabel(label.Name()).Present() {
		p.addError(fmt.Sprintf("duplicate active loop label: %s", label.Name()), p.curToken)
	}
	p.nextToken() // colon
	p.nextToken() // for or while
	switch p.curToken.Type {
	case token.FOR:
		return p.parseForStatement(label)
	case token.WHILE:
		return p.parseWhileStatement(label)
	default:
		p.addError("label must precede for or while", p.curToken)
		return nil
	}
}

func (p *Parser) findLoopLabel(name string) ast.LoopLabel {
	for i := len(p.loopLabels) - 1; i >= 0; i-- {
		label := p.loopLabels[i]
		if label.Name() == name {
			return label
		}
	}
	return ast.LoopLabel{}
}

func (p *Parser) parseControlLabel() ast.LoopLabel {
	// A newline ends a bare break/continue; it does not start a label.
	if p.loopControlEndsHere() || !p.peekTokenIs(token.IDENT) {
		return ast.LoopLabel{}
	}
	p.nextToken()
	label := p.findLoopLabel(p.curToken.Literal)
	if !label.Present() {
		p.addError(fmt.Sprintf("unknown loop label: %s", p.curToken.Literal), p.curToken)
	}
	return label.Reference(p.curToken)
}
