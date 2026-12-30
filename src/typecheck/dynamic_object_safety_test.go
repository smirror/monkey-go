package typecheck_test

import "testing"

func TestDynamicObjectSafety(t *testing.T) {
	reject(t, "interface I{read(self)->Self}", "unknown or unsupported type")
	reject(t, "interface I{read(self,lazy x:i64)->i64}", "requires eager parameters")
	reject(t, "interface I{read(self)->i64};let x:dyn Missing=1", "unknown interface")
	reject(t, "interface I{read(self)->i64};struct N{x:i64};impl N:I{read(self){self.x}};method N.extra(self){42};let x:dyn I=N{x:42};x.extra()", "has no method")
}
