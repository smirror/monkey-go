package compiler_test

import "testing"

const dynamicPrefix = `interface Reader{read(self)->i64};struct A{x:i64};impl A:Reader{read(self){self.x}};struct B{x:i64};impl B:Reader{read(self){self.x*2}};`

func TestVMDynamicInterfaceParity(t *testing.T) {
	for _, source := range []string{
		`let a:dyn Reader=A{x:20};let b:dyn Reader=B{x:11};(a.read(),b.read())`,
		`let readers:Array<dyn Reader>=[A{x:20},B{x:11}];readers.map(fn(r){r.read()})`,
		`fn read<T:Reader>(r:T)->i64{r.read()};let a:dyn Reader=A{x:42};(read(a),read(B{x:21}))`,
		`let mut cell:dyn Reader=A{x:1};let old=cell;cell=B{x:21};(old.read(),cell.read())`,
		`fn make(x:i64)->dyn Reader{A{x:x}};make(42).read()`,
		`fn make<T:Reader>(x:T)->dyn Reader{x};make(B{x:21}).read()`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, dynamicPrefix+source) })
	}
}

func TestVMDynamicGenericReceiver(t *testing.T) {
	assertDestructureParity(t, `interface Reader{read(self)->i64};struct Box<T>{value:T};impl Box<i64>:Reader{read(self){self.value}};let r:dyn Reader=Box<i64>{value:42};r.read()`)
}
