package typecheck_test

import "testing"

func TestNumericTypeParseSignatures(t *testing.T) {
	checkType(t, `i64.parse("1")`, "Result<i64,String>")
	checkType(t, `u128.parse("1")`, "Result<u128,String>")
	checkType(t, `f32.parse("1")`, "Result<f32,String>")
	checkType(t, `enum E{parse(i64)}; E.parse(42)`, "E")
	reject(t, `i64.parse(1)`, "cannot assign i64 to String")
	reject(t, `i64.parse()`, "wrong number of arguments")
	checkType(t, `i64.parse`, "fn(String)->Result<i64,String>")
	checkType(t, `let p=i64.parse; p("42")`, "Result<i64,String>")
	checkType(t, `["1","bad"].map(i64.parse)`, "Array<Result<i64,String>>")
	reject(t, `let p=i64.parse; p(1)`, "cannot assign i64 to String")
	reject(t, `let i64=[1]; i64.parse("1")`, "ambiguous member qualifier")
	reject(t, `i64<Bool>.parse("1")`, "takes no type arguments")
}

func TestDefinedNumericParseSignatures(t *testing.T) {
	checkType(t, `type Score u8; Score.parse("1")`, "Result<Score,String>")
	checkType(t, `type Score u8;type Verified Score;Verified.parse("1")`, "Result<Verified,String>")
	reject(t, `type Score u8;Score.parse(1)`, "cannot assign")
	checkType(t, `type Score u8;Score.parse`, "fn(String)->Result<Score,String>")
	reject(t, `type Label String;Label.parse("x")`, "qualified variant requires a declared enum")
}
