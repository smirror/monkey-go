package builtin

import(
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// ParseNumeric is a recoverable version of the existing decimal text
// conversions. Validate the entire grammar first, then reuse the strict
// conversion's width checks and rounding. For a supported numeric target
// and a well-formed decimal string the only conversion failures are range
// or nonfinite results; no diagnostic message parsing is necessary.
// Incorrect caller arity/type/target is not an ordinary input failure.
func ParseNumeric(target *types.Type,value object.Object)object.Object{
	if !types.RuntimeNumeric(target){return runtimeError("parse requires a primitive numeric target")}
	text,ok:=value.(*object.String)
	if !ok||text==nil{return runtimeError("numeric parse requires STRING")}
	valid:=decimalInteger.MatchString(text.Value)
	if target.Kind()==types.Float{valid=decimalFloat.MatchString(text.Value)}
	if !valid{return Err(&object.String{Value:"invalid_syntax"})}
	converted:=ConvertScalar(target,text)
	if _,failed:=converted.(*object.Error);failed{
		return Err(&object.String{Value:"overflow"})
	}
	return Ok(converted)
}
