package ast

// SyntaxContext distinguishes identifiers introduced by independent macro
// expansions. Its identity is immutable and is preserved when syntax is copied.
// The private byte keeps distinct allocated contexts from sharing an address.
type SyntaxContext struct {
	_ byte
}

func NewSyntaxContext() *SyntaxContext {
	return &SyntaxContext{}
}

// Symbol is a binding name together with its syntax origin. A nil context is
// ordinary source syntax; the displayed identifier remains unchanged.
type Symbol struct {
	Name    string
	Context *SyntaxContext
}

func (i *Identifier) Symbol() Symbol {
	return Symbol{Name: i.Value, Context: i.Context}
}
