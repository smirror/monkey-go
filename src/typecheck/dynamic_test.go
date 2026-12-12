package typecheck_test
import "testing"
func TestDynamicInterfaceTypes(t *testing.T){
	checkType(t,"interface Reader{read(self)->i64}; struct A{x:i64}; impl A:Reader{read(self){self.x}}; let a:dyn Reader=new A{x:42}; a","dyn Reader")
	reject(t,"interface Reader{read(self)->i64}; struct A{x:i64}; let a:dyn Reader=new A{x:42}","missing explicit impl")
}
