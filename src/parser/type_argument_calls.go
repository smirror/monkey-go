package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"slices"
)

// Keep both parses at a named/member bracket followed by a call or member.
// Lexical resolution or receiver typing selects explicit type arguments.
// Ordinary value subscripts retain their existing semantics.
type parseCheckpoint struct {
	parser Parser
	lexer  lexer.Lexer
}

func (p *Parser) checkpoint() parseCheckpoint {
	snapshot := *p
	snapshot.loopLabels = slices.Clone(p.loopLabels)
	return parseCheckpoint{parser: snapshot, lexer: *p.l}
}

func (p *Parser) restore(checkpoint parseCheckpoint) {
	*p = checkpoint.parser
	*p.l = checkpoint.lexer
}

func (p *Parser) tryTypeArgumentCall(left ast.Expression) *ast.IndexExpression {
	if !p.canStartTypeArgument() {
		return nil
	}
	before := p.checkpoint()
	bracket := p.curToken
	args := p.parseTypeArgumentList()
	if len(args) == 0 || !p.validBracketCall(before) {
		p.restore(before)
		return nil
	}
	after := p.checkpoint()
	if value := p.valueIndexAlternative(left, args, before); value != nil {
		value.TypeArguments = args
		return value
	}
	p.restore(after)
	return &ast.IndexExpression{Token: bracket, Left: left, TypeArguments: args}
}

func (p *Parser) canStartTypeArgument() bool {
	switch p.peekToken.Type {
	case token.IDENT, token.FUNCTION, token.LPAREN, token.LBRACKET, token.LBRACE:
		return true
	default:
		return false
	}
}

func (p *Parser) validBracketCall(before parseCheckpoint) bool {
	return (p.peekTokenIs(token.LPAREN) || p.peekTokenIs(token.DOT)) && len(p.errors) == len(before.parser.errors)
}

// A comma-separated bracket can also be a value subscript. Keep both
// alternatives until lexical resolution identifies a known callable.
func (p *Parser) valueIndexAlternative(left ast.Expression, args []*ast.TypeExpression, before parseCheckpoint) *ast.IndexExpression {
	// A bracketed member receiver may be an ordinary value subscript,
	// including a nested multi-coordinate expression. Try its actual value
	// grammar rather than the conservative call-argument heuristic.
	if !p.peekTokenIs(token.DOT) {
		for _, arg := range args {
			if !canBeValueIndex(arg) { return nil }
		}
	}
	p.restore(before)
	value, ok := p.parseValueIndex(left).(*ast.IndexExpression)
	if !ok || !p.validBracketCall(before) {
		return nil
	}
	return value
}

func canBeValueIndex(node *ast.TypeExpression) bool {
	switch node.Form {
	case ast.NamedType, ast.GroupedType:
		// New shorthand can also spell an array, hash, tuple or
		// propagation expression. Never discard a previously valid
		// value parse just because the type grammar grew.
		if containsTypeShorthand(node) { return true }
		return len(node.Arguments) == 0 || (len(node.Arguments) == 1 && canBeValueIndex(node.Arguments[0]))
	default:
		return false
	}
}

func (p *Parser) parseTypeArgumentList() []*ast.TypeExpression {
	var args []*ast.TypeExpression
	for {
		p.nextToken()
		typ := p.parseType()
		if typ == nil {
			return nil
		}
		args = append(args, typ)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return args
}

func containsTypeShorthand(node *ast.TypeExpression) bool {
	return node.Shorthand || slices.ContainsFunc(node.Arguments, containsTypeShorthand)
}
