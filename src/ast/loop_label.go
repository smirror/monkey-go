package ast

import "monkey-go/src/token"

// loopIdentity is unique per parsed loop declaration. Its identity survives
// AST copies, so substituting an argument cannot retarget its control flow.
type loopIdentity struct{ _ byte }

// LoopTarget is a comparable static identity, including macro origin.
type LoopTarget struct {
	identity *loopIdentity
	context  *SyntaxContext
}

// LoopLabel carries the name token (declaration or reference) and the
// statically resolved target. The zero value denotes unlabeled control.
type LoopLabel struct {
	Token  token.Token
	target LoopTarget
}

func NewLoopLabel(tok token.Token) LoopLabel {
	return LoopLabel{Token: tok, target: LoopTarget{identity: &loopIdentity{}}}
}

func (l LoopLabel) Present() bool      { return l.target.identity != nil }
func (l LoopLabel) Name() string       { return l.Token.Literal }
func (l LoopLabel) Target() LoopTarget { return l.target }

func (l LoopLabel) Reference(tok token.Token) LoopLabel {
	l.Token = tok
	return l
}

func (l LoopLabel) InContext(context *SyntaxContext) LoopLabel {
	if l.Present() {
		l.target.context = context
	}
	return l
}

func (l LoopLabel) Matches(other LoopLabel) bool {
	return l.Present() && l.target == other.target
}

func (l LoopLabel) prefix() string {
	if !l.Present() {
		return ""
	}
	return l.Name() + ": "
}

func (l LoopLabel) controlString(keyword string) string {
	if !l.Present() {
		return keyword + ";"
	}
	return keyword + " " + l.Name() + ";"
}
