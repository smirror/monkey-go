package ast

// Contract contains verification-only clauses. Result is bound only in Ensures.
type Contract struct {
	SourceLocation
	Requires, Ensures *BlockStatement
	Result            *Identifier
}

// ContractObservation admits only direct observations of a named input or
// result. Receiver types are checked separately, before method dispatch.
func ContractObservation(n *CallExpression) *FieldExpression {
	if field := ContractOptionMethod(n); field != nil {
		return field
	}
	field, ok := n.Function.(*FieldExpression)
	if !ok || field.Name.Literal != "len" {
		return nil
	}
	if _, ok := field.Left.(*Identifier); !ok || len(n.Arguments) != 0 {
		return nil
	}
	return field
}

// ContractOptionMethod recognizes the two Option observations.
// The type checker must also confirm that the named receiver is an Option.
func ContractOptionMethod(n *CallExpression) *FieldExpression {
	field, ok := n.Function.(*FieldExpression)
	if !ok {
		return nil
	}
	if _, ok := field.Left.(*Identifier); !ok {
		return nil
	}
	name, arity := field.Name.Literal, len(n.Arguments)
	if name == "isSome" && arity == 0 {
		return field
	}
	if name == "unwrapOr" && arity == 1 {
		return field
	}
	return nil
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
