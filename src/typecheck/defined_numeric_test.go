package typecheck_test

import "testing"

func TestDefinedNumericStaticTypes(t *testing.T) {
	checkType(t, `type Id i64; let a:Id=1; a+2`, "Id")
	checkType(t, `type Id i64;  Id(2)`, "Id")
	checkType(t, `type Id i64; Id(1)==1`, "Bool")
	checkType(t, `type Id i64; i64(Id(1))`, "i64")
	checkType(t, `type Id u128; let a:Array<Id>=[1,18446744073709551616]; a`, "Array<Id>")
	checkType(t, `type Id i64; let f=fn<T>(x:T)->T{x}; f(Id(1))`, "Id")
	reject(t, `type Id i64; let a:Id=i64(1)`, "cannot assign")
	reject(t, `type A i64; type B i64; A(1)==B(1)`, "operator")
	reject(t, `type Id u8; Id(256)`, "out of range")
	reject(t, `type Id Never`, "supported closed value type")
}
