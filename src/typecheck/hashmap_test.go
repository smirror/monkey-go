package typecheck_test

import "testing"

func TestHashMapValueMethods(t *testing.T) {
	checkType(t, `let m:HashMap<u8,Option<i64>>={};m.merge({1:none()}).remove(2)`, "HashMap<u8,Option<i64>>")
	checkType(t, `{}.merge({true:"ok"})`, "HashMap<Bool,String>")
	checkType(t, `{"x":()}.contains("x")`, "Bool")
	checkType(t, `"abc".contains("b")`, "Bool")
	reject(t, `[1].remove(0)`, "remove requires HashMap")
	reject(t, `{1:true}.merge({2:3})`, "cannot assign i64 to Bool")
	reject(t, `type Id i64;let ids:HashMap<Id,Unit>={};let k:i64=0;ids.contains(k)`, "cannot assign i64 to Id")
}
