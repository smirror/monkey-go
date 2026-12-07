package ast

// MemberTypeQualifier extracts a type syntax candidate without resolving it.
// The caller must establish that this is a type name, not a value subscript.
func MemberTypeQualifier(field *FieldExpression) (*Identifier, []*TypeExpression) {
	switch left := field.Left.(type) {
	case *Identifier:
		return left, nil
	case *IndexExpression:
		if len(left.TypeArguments) != 0 {
			if name, ok := left.Left.(*Identifier); ok { return name, left.TypeArguments }
		}
	}
	return nil, nil
}

// TypeQualifier is used only for members already resolved as type-qualified.
func TypeQualifier(field *FieldExpression) *TypeExpression {
	if namespace,ok:=field.Left.(*FieldExpression);ok {
		if owner,ok:=namespace.Left.(*Identifier);ok {
			typ:=&TypeExpression{Token:namespace.Name,Qualifier:owner.Token,Form:NamedType}
			SetSpan(typ,namespace.Span())
			return typ
		}
	}
	name, args := MemberTypeQualifier(field)
	if name == nil { return nil }
	typ := &TypeExpression{Token: name.Token, Form: NamedType, Arguments: args}
	SetSpan(typ, field.Left.Span())
	return typ
}
