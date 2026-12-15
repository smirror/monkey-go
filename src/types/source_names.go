package types

// Source names are shared by annotation and qualified member resolution.
// This is the language's implemented type namespace, not every descriptor.
var sourcePrimitives = map[string]*Type{
	"i8": I8, "i16": I16, "i32": I32, "i64": I64, "i128": I128,
	"u8": U8, "u16": U16, "u32": U32, "u64": U64, "u128": U128,
	"f32": F32, "f64": F64, "Bool": Bool,
	"String": Text, "Unit": UnitType, "None": NoneType,
	"Never": NeverType, "Range": IntRange,
}

var sourceConstructors = map[string]Kind{
	"Array": Array, "HashMap": HashMap, "Iterator": Iterator, "Stream": Stream,
	"Option": Option, "Result": Result, "Tuple": Tuple, "Matrix": Matrix, "Tensor": Tensor,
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
