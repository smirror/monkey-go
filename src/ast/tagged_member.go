package ast

// Option and Result use ordinary qualified member syntax but retain their
// dedicated tag representations and coverage rules.
func IsTaggedQualifier(field *FieldExpression) bool {
	name, _ := MemberTypeQualifier(field)
	return name != nil && (name.Value == "Option" || name.Value == "Result")
}

func TagPatternKind(qualifier, tag string) (PatternKind, bool) {
	switch qualifier + "." + tag {
	case "Option.Some":
		return SomePattern, true
	case "Option.None":
		return NonePattern, true
	case "Result.Ok":
		return OkPattern, true
	case "Result.Err":
		return ErrPattern, true
	default:
		return WildcardPattern, false
	}
}

func TaggedConstructor(field *FieldExpression) string {
	name, _ := MemberTypeQualifier(field)
	if name == nil {
		return ""
	}
	kind, ok := TagPatternKind(name.Value, field.Name.Literal)
	if !ok {
		return ""
	}
	switch kind {
	case SomePattern:
		return "some"
	case NonePattern:
		return "none"
	case OkPattern:
		return "ok"
	case ErrPattern:
		return "err"
	default:
		return ""
	}
}
