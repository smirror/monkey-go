package vmrepl

import (
	"monkey-go/src/vm"
	"testing"
)

func TestPersistentDynamicDispatch(t *testing.T) {
	s := NewSession(vm.Options{})
	want(t, s, `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};()`, "()")
	want(t, s, `let r:dyn Reader=P{x:42};r.read()`, "42")
	want(t, s, `fn read(x:dyn Reader)->i64{x.read()};()`, "()")
	want(t, s, `struct Q{x:i64};impl Q:Reader{read(self){self.x+1}};let q:dyn Reader=Q{x:41};read(q)`, "42")
	want(t, s, `read(r)`, "42")
}
