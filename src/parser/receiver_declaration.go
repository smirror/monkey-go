package parser

import "monkey-go/src/token"

// method/impl are contextual. A bracketed identifier followed by a
// receiver type starts a declaration; ordinary indexing and generic
// calls on values named method/impl remain expressions. Scan a copied
// lexer, without committing speculative tokens or diagnostics.
func(p *Parser) receiverDeclarationStart()bool{
	if p.peekTokenIs(token.IDENT){return true}
	if !p.peekTokenIs(token.LBRACKET){return false}
	probe:=*p.l
	depth:=1
	for depth>0{
		tok:=probe.NextToken()
		switch tok.Type{
		case token.EOF,token.ILLEGAL:return false
		case token.LBRACKET:depth++
		case token.RBRACKET:depth--
		}
	}
	return probe.NextToken().Type==token.IDENT
}
