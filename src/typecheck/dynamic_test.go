package typecheck_test

import "testing"

func TestDynamicIntersectionTypes(t *testing.T) {
	checkType(t, multipleContracts+bothImpls+`let x:dyn (Writer + Reader)=P{x:1};x`, "dyn (Reader + Writer)")
	checkType(t, multipleContracts+bothImpls+`let x:dyn (Reader + Writer)=P{x:1};x.write()`, "i64")
	reject(t, multipleContracts+`interface AlsoReads{read(self)->i64};fn f(x:dyn (Reader + AlsoReads)){x.read()}`, "conflicting dynamic method read")
	reject(t, multipleContracts+`fn f(x:dyn (Reader + Missing)){x.read()}`, "unknown interface constraint Missing")
}

func TestDynamicInterfaceTypes(t *testing.T) {
	checkType(t, "interface Reader{read(self)->i64}; struct A{x:i64}; impl A:Reader{read(self){self.x}}; let a:dyn Reader=A{x:42}; a", "dyn Reader")
	reject(t, "interface Reader{read(self)->i64}; struct A{x:i64}; let a:dyn Reader=A{x:42}", "missing explicit impl")
}
