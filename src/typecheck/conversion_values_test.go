package typecheck_test

import "testing"

func TestContextualConversionValueTypes(t *testing.T) {
	checkType(t, `["1","2"].map(int)`, "Array<i64>")
	checkType(t, `[1,2].map(float)`, "Array<f64>")
	checkType(t, `[true,false].map(string)`, "Array<String>")
	checkType(t, `let f:fn(String)->i64=int; f`, "fn(String)->i64")
	checkType(t, `let a:Array<String>=[]; a.map(int)`, "Array<i64>")
	checkType(t, `let int=fn(x:Bool){x}; [true,false].map(int)`, "Array<Bool>")
	reject(t, `[[1]].map(int)`, "cannot convert")
	reject(t, `let f=int`, "no static type for int")
}
