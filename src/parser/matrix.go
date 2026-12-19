package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A comma separates elements; a semicolon inside the outer brackets
// introduces a rectangular matrix. A trailing semicolon can mark one row.
func (p *Parser) parseArrayLiteral() ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	open := p.curToken
	if p.peekTokenIs(token.RBRACKET) {
		p.nextToken()
		return &ast.ArrayLiteral{Token: open}
	}
	p.nextToken()
	first := p.parseArrayRow(true)
	if first == nil {
		return nil
	}
	if !p.peekTokenIs(token.SEMICOLON) {
		if !p.expectPeek(token.RBRACKET) {
			return nil
		}
		return &ast.ArrayLiteral{Token: open, Elements: first}
	}
	return p.parseMatrixRows(open, first)
}

func (p *Parser) parseArrayRow(first bool) []ast.Expression {
	var row []ast.Expression
	for {
		value := p.parseExpression(LOWEST)
		if value == nil {
			return nil
		}
		row = append(row, value)
		if !p.peekTokenIs(token.COMMA) {
			return row
		}
		p.nextToken()
		// Only the first row can still be an ordinary array.
		if first && p.peekTokenIs(token.RBRACKET) {
			return row
		}
		p.nextToken()
	}
}

func (p *Parser) parseMatrixRows(open token.Token, first []ast.Expression) ast.Expression {
	matrix := &ast.MatrixLiteral{Token: open, Rows: 1, Columns: len(first), Elements: first}
	for p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
		if p.peekTokenIs(token.RBRACKET) {
			break
		}
		p.nextToken()
		row := p.parseArrayRow(false)
		if row == nil {
			return nil
		}
		if len(row) != matrix.Columns {
			p.addError("matrix rows must have equal length", p.curToken)
			return nil
		}
		matrix.Rows++
		matrix.Elements = append(matrix.Elements, row...)
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return matrix
}
