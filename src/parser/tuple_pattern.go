package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Nonempty tuple patterns require a comma, just like tuple literals.
// Empty parentheses are handled by the existing Unit literal pattern.
func (p *Parser) parseTuplePattern(pattern *ast.Pattern) bool {
	pattern.Kind = ast.TuplePattern
	p.nextToken()
	first := p.parsePattern()
	if first == nil || !p.expectPeek(token.COMMA) {
		return false
	}
	pattern.Elements = []*ast.Pattern{first}
	for !p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		element := p.parsePattern()
		if element == nil {
			return false
		}
		pattern.Elements = append(pattern.Elements, element)
		if p.peekTokenIs(token.RPAREN) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return false
		}
	}
	return p.expectPeek(token.RPAREN)
}

func (p *Parser) uniquePatternBinders(pattern *ast.Pattern) bool {
	if duplicate := pattern.DuplicateBinder(); duplicate != nil {
		p.addError("duplicate pattern binding: "+duplicate.Value, duplicate.Token)
		return false
	}
	return true
}
