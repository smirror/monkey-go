package ast

// MemberTypeQualifier extracts a type syntax candidate without resolving it.
// The caller must establish that this is a type name, not a value subscript.
func MemberTypeQualifier(field *FieldExpression) (*Identifier, []*TypeExpression) {
	switch left := field.Left.(type) {
	case *Identifier:
		return left, nil
	case *IndexExpression:
		if len(left.TypeArguments) != 0 {
			if name, ok := left.Left.(*Identifier); ok {
				return name, left.TypeArguments
			}
		}
	}
	return nil, nil
}

// BuiltinConstructor identifies built-in calls on a resolved type qualifier.
// Iterator.unfold has no free-function spelling or pattern counterpart.
func BuiltinConstructor(field *FieldExpression) string {
	if field.Name.Literal == "unfold" {
		if owner, _ := MemberTypeQualifier(field); owner != nil && owner.Value == "Iterator" {
			return "Iterator.unfold"
		}
	}
	return TaggedConstructor(field)
}

// ModuleTypeQualifier extracts the candidate module name, exported type
// name and any explicit arguments. It does not resolve either namespace.
func ModuleTypeQualifier(field *FieldExpression) (*Identifier, *TypeExpression) {
	base := field.Left
	var args []*TypeExpression
	if index, ok := base.(*IndexExpression); ok {
		if len(index.TypeArguments) == 0 {
			return nil, nil
		}
		base, args = index.Left, index.TypeArguments
	}
	if namespace, ok := base.(*FieldExpression); ok {
		if owner, ok := namespace.Left.(*Identifier); ok {
			typ := &TypeExpression{Token: namespace.Name, Qualifier: owner.Token, Form: NamedType, Arguments: args}
			SetSpan(typ, field.Left.Span())
			return owner, typ
		}
	}
	return nil, nil
}

// TypeQualifier is used only for members already resolved as type-qualified.
func TypeQualifier(field *FieldExpression) *TypeExpression {
	if _, typ := ModuleTypeQualifier(field); typ != nil {
		return typ
	}
	name, args := MemberTypeQualifier(field)
	if name == nil {
		return nil
	}
	typ := &TypeExpression{Token: name.Token, Form: NamedType, Arguments: args}
	SetSpan(typ, field.Left.Span())
	return typ
}
