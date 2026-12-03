package parser

import "monkey-go/src/token"

// The current token is the opening brace. Types and expressions share
// the ordered name-colon-comma grammar, including a trailing comma.
func parseNamedFields[T any](p *Parser, read func(token.Token) (T, bool)) ([]T, bool) {
	var fields []T
	for !p.peekTokenIs(token.RBRACE) {
		name, ok := p.parseFieldName()
		if !ok {
			return nil, false
		}
		field, ok := read(name)
		if !ok {
			return nil, false
		}
		fields = append(fields, field)
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return nil, false
		}
	}
	return fields, p.expectPeek(token.RBRACE)
}

func (p *Parser) parseFieldName() (token.Token, bool) {
	if !p.expectPeek(token.IDENT) {
		return token.Token{}, false
	}
	name := p.curToken
	if !p.expectPeek(token.COLON) {
		return name, false
	}
	p.nextToken()
	return name, true
}
