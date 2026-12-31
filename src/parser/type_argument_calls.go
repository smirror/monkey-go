package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"slices"
)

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

func (p *Parser) tryTypeArgumentCall(left ast.Expression, named bool) *ast.IndexExpression {
	if p.curToken.Span.End.Offset != p.peekToken.Span.Start.Offset {
		return nil
	}
	before := p.checkpoint()
	p.openAngle()
	if !p.canStartTypeArgument() {
		p.restore(before)
		return nil
	}
	bracket := p.curToken
	args := p.parseTypeArgumentList(named)
	if len(args) == 0 || !p.validBracketCall(named) {
		p.restore(before)
		return nil
	}
	return &ast.IndexExpression{Token: bracket, Left: left, TypeArguments: args}
}

func (p *Parser) canStartTypeArgument() bool {
	switch p.peekToken.Type {
	case token.INT, token.IDENT, token.FUNCTION, token.LPAREN, token.LBRACKET, token.LBRACE:
		return true
	default:
		return false
	}
}

func (p *Parser) validBracketCall(allowQualifier bool) bool {
	return p.peekTokenIs(token.LPAREN) || (allowQualifier && p.peekTokenIs(token.DOT))
}

// Literals are arguments, not standalone types. Tensor ranks still use
// parseFixedSequenceRank, with their own normalization and range limit.
func (p *Parser) parseGenericArgument() *ast.TypeExpression {
	if !p.curTokenIs(token.INT) {
		return p.parseType()
	}
	p.integerText() // enforce the same radix spelling as value literals
	arg := &ast.TypeExpression{Token: p.curToken, Form: ast.NaturalLiteral}
	p.locate(arg, arg.Token.Span)
	return arg
}

func (p *Parser) parseTypeArgumentList(named bool) []*ast.TypeExpression {
	var args []*ast.TypeExpression
	for {
		p.nextToken()
		typ := p.parseGenericArgument()
		if typ == nil {
			return nil
		}
		args = append(args, typ)
		if !p.moreListItems(token.GT) {
			break
		}
	}
	// For computed callees, preserve the outer list in [one()<x,y>(0)].
	// A final comma before '>' cannot start a comparison operand. Count
	// only top-level type arguments; nested types own their separators.
	needsFinalComma := !named && len(args) > 1
	if needsFinalComma && !p.curTokenIs(token.COMMA) {
		return nil
	}
	if !p.closeAngle() {
		return nil
	}
	return args
}

func (p *Parser) legacyGeneric() {
	p.addError("use <...> instead of [...] for generic parameters and type arguments", p.peekToken)
}

// GenericDelimiters returns byte offsets for the formatter, including nested closers.
func (p *Parser) GenericDelimiters() []int { return p.angles }

func (p *Parser) openAngle() {
	p.angles = append(p.angles, p.peekToken.Span.Start.Offset)
	p.nextToken()
}

// A trailing comma may precede one or more closers and an assignment.
func (p *Parser) angleCloserAhead() bool {
	switch p.peekToken.Type {
	case token.GT, token.SHR, token.GTE, token.SHR_ASSIGN:
		return true
	}
	return false
}

// Split only in type context. Nested closers may share a token with assignment.
func (p *Parser) closeAngle() bool {
	t := p.peekToken
	switch t.Type {
	case token.GT:
		p.nextToken()
	case token.SHR, token.GTE, token.SHR_ASSIGN:
		p.curToken = t
		p.curToken.Type = token.GT
		p.curToken.Literal = ">"
		p.peekToken.Literal = t.Literal[1:]
		p.peekToken.Type = token.TokenType(p.peekToken.Literal)
		p.peekToken.Span.Start.Offset++
		p.peekToken.Span.Start.Column++
		p.curToken.Span.End = p.peekToken.Span.Start
	default:
		p.peekError(token.GT)
		return false
	}
	p.angles = append(p.angles, t.Span.Start.Offset)
	return true
}
