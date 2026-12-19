package ast

// Contract contains verification-only clauses. Result is bound only in Ensures.
type Contract struct {
	SourceLocation
	Requires, Ensures *BlockStatement
	Result            *Identifier
}

func (c *Contract) TokenLiteral() string {
	if c.Requires != nil {
		return "requires"
	}
	return "ensures"
}

func (c *Contract) String() string {
	text := ""
	if c.Requires != nil {
		text += " requires { " + c.Requires.String() + " }"
	}
	if c.Ensures != nil && c.Result != nil {
		text += " ensures(" + c.Result.String() + ") { " + c.Ensures.String() + " }"
	}
	return text
}

func (c *Contract) copy(visit Modifier) *Contract {
	return &Contract{
		SourceLocation: c.SourceLocation,
		Requires:       modifyBlock(c.Requires, visit),
		Result:         copyIdentifier(c.Result, visit),
		Ensures:        modifyBlock(c.Ensures, visit),
	}
}
