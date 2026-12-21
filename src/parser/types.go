package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strconv"
)

// Type grammar in annotations, aliases and explicit type arguments:
// type = atom { "|" atom }
// atom = primary { "?" }
// primary = [ module "." ] name [ "<" type { "," type } ">" ]
//
//	| "[" type [ ";" ] "]" | "{" type ":" type "}"
//	| "(" [ type [ "," [ type { "," type } [ "," ] ] ] ] ")"
//	| "fn" "(" [ parameter { "," parameter } ] ")" "->" type
//
// parameter = [ "lazy" ] type
// A callable result consumes a full type, so group a callable to union it.
func (p *Parser) parseBindingType(binder *ast.Identifier) bool {
	p.nextToken() // colon
	p.nextToken()
	binder.Annotation = p.parseType()
	return binder.Annotation != nil
}

// Callable parameter annotations use ordinary type expressions. Keep a
// targeted migration diagnostic for the removed anonymous bound spelling.
func (p *Parser) parseCallableParameterType() *ast.TypeExpression {
	if p.curTokenIs(token.IDENT) && p.curToken.Literal == "impl" && p.peekTokenIs(token.IDENT) {
		p.addError("anonymous interface bounds were removed; declare a named type parameter such as T: Reader", p.curToken)
		return nil
	}
	return p.parseType()
}

func (p *Parser) parseType() *ast.TypeExpression {
	start := p.curToken.Span
	first := p.parseTypeAtom()
	if first == nil || !p.peekTokenIs(token.PIPE) {
		return first
	}
	union := &ast.TypeExpression{Token: p.peekToken, Form: ast.UnionType, Arguments: []*ast.TypeExpression{first}}
	for p.peekTokenIs(token.PIPE) {
		p.nextToken()
		p.nextToken()
		member := p.parseTypeAtom()
		if member == nil {
			return nil
		}
		union.Arguments = append(union.Arguments, member)
	}
	p.locate(union, start)
	return union
}

func (p *Parser) parseTypeAtom() *ast.TypeExpression {
	return p.parseTypeAtomQualified(true)
}

// Member declarations and patterns reserve the final dot for the member.
// A preceding module qualifier may be recognized without consuming that dot.
func (p *Parser) parseMemberTypeAtom() *ast.TypeExpression {
	qualified := false
	if p.curTokenIs(token.IDENT) && p.peekTokenIs(token.DOT) {
		before := p.checkpoint()
		candidate:=p.parseTypeAtomQualified(true)
		qualified=candidate!=nil && p.peekTokenIs(token.DOT) && len(p.errors)==len(before.parser.errors)
		p.restore(before)
	}
	return p.parseTypeAtomQualified(qualified)
}

func (p *Parser) parseTypeAtomQualified(qualified bool) *ast.TypeExpression {
	start := p.curToken.Span
	result := p.parseTypePrimaryQualified(qualified)
	if result == nil { return nil }
	for p.peekTokenIs(token.QUESTION) {
		p.nextToken()
		result = shorthandType(p.curToken, "Option", result)
		p.locate(result, start)
	}
	return result
}

// A record prefix probes only a primary, so an expression's propagation
// operator can never become an outer Option record qualifier.
func (p *Parser) parseTypePrimaryQualified(qualified bool) *ast.TypeExpression {
	start := p.curToken.Span
	var result *ast.TypeExpression
	switch p.curToken.Type {
	case token.IDENT:
		if p.curToken.Literal=="dyn" && p.peekTokenIs(token.IDENT) {
			open:=p.curToken
			p.nextToken()
			contract:=p.parseConstraintName()
			if contract==nil{return nil}
			result=&ast.TypeExpression{Token:open,Form:ast.DynamicType,Constraint:contract}
		}else{result = p.parseNamedType(qualified)}
	case token.LPAREN:
		result = p.parseGroupedType()
	case token.LBRACKET:
		result = p.parseSequenceType()
	case token.LBRACE:
		result = p.parseHashMapType()
	case token.FUNCTION:
		result = p.parseFunctionType()
	default:
		p.addError("expected type expression", p.curToken)
		return nil
	}
	if result != nil {
		p.locate(result, start)
	}
	return result
}

func (p *Parser) parseNamedType(qualified bool) *ast.TypeExpression {
	named := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	if qualified && p.peekTokenIs(token.DOT) {
		named.Qualifier = p.curToken
		p.nextToken()
		if !p.expectPeek(token.IDENT) { return nil }
		named.Token = p.curToken
	}
	if p.peekTokenIs(token.LBRACKET) {
		p.legacyGeneric()
		return nil
	}
	if !p.peekTokenIs(token.LT) {
		return named
	}
	return p.parseNamedTypeArguments(named)
}

func (p *Parser) parseNamedTypeArguments(named *ast.TypeExpression) *ast.TypeExpression {
	p.openAngle()
	for {
		p.nextToken()
		arg := p.parseType()
		if arg == nil {
			return nil
		}
		named.Arguments = append(named.Arguments, arg)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
		if p.hasFixedSequenceRank(named) {
			return p.parseFixedSequenceRank(named)
		}
	}
	if !p.closeAngle() {
		return nil
	}
	return named
}

func (p *Parser) parseGroupedType() *ast.TypeExpression {
	group := &ast.TypeExpression{Token: p.curToken, Form: ast.GroupedType}
	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return group
	}
	p.nextToken()
	member := p.parseType()
	if member == nil { return nil }
	if !p.peekTokenIs(token.COMMA) {
		if !p.expectPeek(token.RPAREN) { return nil }
		group.Arguments = []*ast.TypeExpression{member}
		return group
	}
	tuple := shorthandType(group.Token, "Tuple", member)
	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		if p.peekTokenIs(token.RPAREN) { break }
		p.nextToken()
		element := p.parseType()
		if element == nil { return nil }
		tuple.Arguments = append(tuple.Arguments, element)
	}
	if !p.expectPeek(token.RPAREN) { return nil }
	return tuple
}

func (p *Parser) parseFunctionType() *ast.TypeExpression {
	fn := &ast.TypeExpression{Token: p.curToken, Form: ast.FunctionType}
	typeParams, ok := p.parseOptionalGenericParameters(token.FUNCTION)
	if !ok {
		return nil
	}
	fn.TypeParameters = typeParams
	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	if !p.peekTokenIs(token.RPAREN) && !p.parseTypeParameters(fn) {
		return nil
	}
	if !p.expectPeek(token.RPAREN) || !p.expectPeek(token.ARROW) {
		return nil
	}
	p.nextToken()
	fn.Result = p.parseType()
	if fn.Result == nil {
		return nil
	}
	return fn
}

func (p *Parser) parseTypeParameters(fn *ast.TypeExpression) bool {
	for {
		p.nextToken()
		byName := p.isLazyTypeParameter()
		if byName {
			p.nextToken()
		}
		typ := p.parseCallableParameterType()
		if typ == nil { return false }
		fn.Parameters = append(fn.Parameters, ast.TypeParameter{Type: typ, ByName: byName})
		if !p.peekTokenIs(token.COMMA) {
			return true
		}
		p.nextToken()
	}
}

func (p *Parser) isLazyTypeParameter() bool {
	if p.curToken.Literal != "lazy" {
		return false
	}
	switch p.peekToken.Type {
	case token.IDENT, token.LPAREN, token.FUNCTION, token.LBRACKET, token.LBRACE:
		return true
	default:
		return false
	}
}


// Constraints are named interface declarations, optionally qualified by an
// imported module. They do not admit arbitrary type expressions.
func (p *Parser) parseConstraintName() *ast.TypeExpression {
	start:=p.curToken.Span
	typ:=&ast.TypeExpression{Token:p.curToken,Form:ast.NamedType}
	if p.peekTokenIs(token.DOT) {
		typ.Qualifier=p.curToken
		p.nextToken()
		if !p.expectPeek(token.IDENT) {return nil}
		typ.Token=p.curToken
	}
	p.locate(typ,start)
	return typ
}

// A rank literal is special only in the second argument of the
// unqualified built-in Tensor spelling.
func (p *Parser) hasFixedSequenceRank(named *ast.TypeExpression) bool {
	if named.Qualifier.Literal != "" || named.Token.Literal != "Tensor" {
		return false
	}
	return len(named.Arguments) == 1 && p.peekTokenIs(token.INT)
}

// Ranks one and two normalize to the existing canonical sequence names.
// Other fixed ranks retain a value parameter on the named type syntax.
func (p *Parser) parseFixedSequenceRank(named *ast.TypeExpression) *ast.TypeExpression {
	p.nextToken()
	rank, err := strconv.ParseUint(p.integerText(), 0, 64)
	if err != nil || rank > types.MaxSourceTensorRank {
		p.addError("invalid Tensor rank literal: expected rank 0..64", p.curToken)
		return nil
	}
	if !p.closeAngle() { return nil }
	switch rank {
	case 1:
		return shorthandType(named.Token, "Array", named.Arguments[0])
	case 2:
		return shorthandType(named.Token, "Matrix", named.Arguments[0])
	default:
		named.TensorRank = strconv.FormatUint(rank,10)
		return named
	}
}
