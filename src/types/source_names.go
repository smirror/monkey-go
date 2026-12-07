package types

// Source names are shared by annotation and qualified member resolution.
// This is the language's implemented type namespace, not every descriptor.
var sourcePrimitives = map[string]*Type{
	"i64": I64, "f64": F64, "i32": I32, "u8": U8, "u32": U32, "f32": F32, "Bool": Bool,
	"String": Text, "Unit": UnitType, "None": NoneType,
	"Never": NeverType, "Range": IntRange,
}

var sourceConstructors = map[string]Kind{
	"Array": Array, "HashMap": HashMap,
	"Option": Option, "Result": Result, "Tuple": Tuple, "Ref": Ref, "Matrix": Matrix,
}

func SourcePrimitive(name string) (*Type, bool) {
	typ, ok := sourcePrimitives[name]
	return typ, ok
}

func SourceConstructor(name string) (Kind, bool) {
	kind, ok := sourceConstructors[name]
	return kind, ok
}

func IsSourceTypeName(name string) bool {
	_, primitive := SourcePrimitive(name)
	_, constructor := SourceConstructor(name)
	return primitive || constructor
}
