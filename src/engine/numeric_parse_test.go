package engine

import "testing"

func TestRecoverableNumericParsing(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `(i64.parse("42"),i64.parse("bad"),u8.parse("256"),u128.parse("18446744073709551616"),f32.parse("1.25"))`, "(Ok(42), Err(invalid_syntax), Err(overflow), Ok(18446744073709551616), Ok(1.25))")
		executeTypedWant(t, s, `let mut out=[0]; for text in ["10","bad","20"]{match i64.parse(text){Result.Ok(n)=>{out=out.push(n)},Result.Err(_)=>()}}; out`, "[0, 10, 20]")
		executeTypedWant(t, s, `i64.parse("42").andThen(fn(n){ok(n+1)})`, "Ok(43)")
		executeTypedWant(t, s, `let parse=i64.parse; (parse("42"),parse("bad"))`, "(Ok(42), Err(invalid_syntax))")
		executeTypedWant(t, s, `["1","bad"].map(i64.parse)`, "[Ok(1), Err(invalid_syntax)]")
		typedFailureWant(t, s, `i64("bad")`, "invalid integer string")
		if typed {
			typedFailureWant(t, s, `i64.parse(42)`, "cannot assign i64 to String")
			typedFailureWant(t, s, `i64.parse()`, "wrong number of arguments")
		} else {
			typedFailureWant(t, s, `i64.parse(42)`, "numeric parse requires STRING")
			typedFailureWant(t, s, `i64.parse()`, "numeric parse requires exactly one argument")
		}
	}
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `u8.parse("255")`, "Ok(255)")
	executeTypedWant(t, s, `fn doubled(s:String)->Result<i64,String>{let n=i64.parse(s)?;ok(n*2)}; (doubled("21"),doubled("bad"))`, "(Ok(42), Err(invalid_syntax))")
	executeTypedWant(t, s, `enum E{parse(String)}; E.parse("text")`, "E.parse(text)")
	executeTypedWant(t, s, `type Score u8; let parseScore=Score.parse; parseScore("42")`, "Ok(Score(42))")
	executeTypedWant(t, s, `parseScore("256")`, "Err(overflow)")
	typedFailureWant(t, s, `let i64=[1]; i64.parse("1")`, "ambiguous member qualifier")
	executeTypedWant(t, s, `i64.parse("7")`, "Ok(7)")
}
func TestRecoverableNumericParseModuleType(t *testing.T) {
	files := memoryModules{"lib.mk": `type Byte u8; {"Byte":Byte}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; (lib.Byte.parse("255"),lib.Byte.parse("256"))`, "(Ok(Byte(255)), Err(overflow))")
	executeTypedWant(t, s, `let parseByte=lib.Byte.parse; (parseByte("255"),parseByte("256"))`, "(Ok(Byte(255)), Err(overflow))")
}
