package builtin

import (
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// ParseNumeric is a recoverable version of the existing decimal text
// conversions. Validate the entire grammar first, then reuse the strict
// conversion's width checks and rounding. For a supported numeric target
// and a well-formed decimal string the only conversion failures are range
// or nonfinite results; no diagnostic message parsing is necessary.
// Incorrect caller arity/type/target is not an ordinary input failure.
func ParseNumeric(target *types.Type, value object.Object) object.Object {
	base := types.ScalarBase(target)
	if !types.RuntimeNumeric(base) {
		return runtimeError("parse requires a numeric target")
	}
	text, ok := value.(*object.String)
	if !ok || text == nil {
		return runtimeError("numeric parse requires STRING")
	}
	valid := decimalInteger.MatchString(text.Value)
	if base.Kind() == types.Float {
		valid = decimalFloat.MatchString(text.Value)
	}
	if !valid {
		return Err(&object.String{Value: "invalid_syntax"})
	}
	converted := ConvertScalar(base, text)
	if _, failed := converted.(*object.Error); failed {
		return Err(&object.String{Value: "overflow"})
	}
	return Ok(wrapParsedNumeric(target, converted))
}

// parse explicitly requests a destination identity; wrap the validated
// primitive through the declared immediate-base chain. No intermediate
// nominal conversion is made implicit for ordinary Type(value) calls.
func wrapParsedNumeric(target *types.Type, value object.Object) object.Object {
	if target.Kind() != types.Defined {
		return value
	}
	base := wrapParsedNumeric(target.DefinedBase(), value)
	return ConvertScalar(target, base)
}

// Capture the exact destination descriptor, not a lexical receiver or name.
func NumericParser(target *types.Type) *object.Builtin {
	return &object.Builtin{Fn: func(args ...object.Object) object.Object {
		if len(args) != 1 {
			return runtimeError("numeric parse requires exactly one argument")
		}
		return ParseNumeric(target, args[0])
	}}
}
