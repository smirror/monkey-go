package types

// DynamicInterface is an explicit, closed existential over one declared
// interface. Its identity is the contract's nominal identity, not its name.
func DynamicInterface(contract *Interface) *Type {
	if contract == nil { return nil }
	return &Type{kind:Dynamic,id:ID("dyn<"+string(contract.ID())+">"),constraint:contract}
}

func (t *Type) DynamicContract() *Interface {
	if t.Kind()!=Dynamic { return nil }
	return t.constraint
}
