package parser

import "monkey-go/src/ast"

func (p *Parser) parsePropagation(operand ast.Expression) ast.Expression {
	if p.bodyKind == deferBody {
		p.addError("postfix ? cannot leave a defer block", p.curToken)
	}
	return &ast.PropagateExpression{Token: p.curToken, Operand: operand}
}
