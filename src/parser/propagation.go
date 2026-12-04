package parser

import "monkey-go/src/ast"

func (p *Parser) parsePropagation(operand ast.Expression) ast.Expression {
	return &ast.PropagateExpression{Token:p.curToken,Operand:operand}
}
