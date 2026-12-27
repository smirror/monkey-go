package typecheck_test

import "testing"

const readAdder = `interface Reader { read(self)->i64 }
interface Adder { add(self, n:i64)->i64 }
interface ReadAdder { Reader, Adder }
struct Cell { value:i64 };`

func TestNamedComposition(t *testing.T) {
	const impl = `impl Cell: ReadAdder { read(self){self.value} add(self,n){self.value+n} };`
	checkType(t, readAdder+impl+`let x:dyn ReadAdder=Cell{value:42};x`, "dyn ReadAdder")
	checkType(t, readAdder+impl+`interface R{Reader};let x:dyn R=Cell{value:42};let y:dyn Reader=x;y`, "dyn Reader")
	checkType(t, readAdder+impl+`fn f<T:ReadAdder>(v:T){v.add(v.read())};let g:fn<T:Adder+Reader>(T)->i64=f;g(Cell{value:21})`, "i64")
}

func TestInvalidComposition(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`interface Bad { Reader, Missing }`, "unknown interface constraint Missing"},
		{`interface Bad { Reader, Cell }`, "unknown interface constraint Cell"},
		{`interface Loop { Loop }`, "unknown interface constraint Loop"},
		{`interface ReadAdder { Adder }`, "duplicate or reserved type name"},
		{`interface Other{read(self)->i64};interface Bad { ReadAdder, Other }`, "conflicting embedded method read"},
		{`interface Other{read(self)->String};interface Bad { Reader, Other }`, "conflicting embedded method read"},
		{`impl Cell:Reader{read(self){self.value}};method Cell.add(self,n:i64){self.value+n};let x:dyn ReadAdder=Cell{value:0}`, "does not satisfy interface Adder"},
		{`impl Cell:ReadAdder{read(self){self.value}}`, "missing method add"},
		{`impl Cell:Reader{read(self){self.value}};impl Cell:ReadAdder{}`, "duplicate impl of Reader"},
		{`impl Cell:ReadAdder{read(self){self.value} add(self,n){self.value+n}};impl Cell:Adder{}`, "duplicate impl of Adder"},
		{`interface Sized{len(self)->i64};interface Size{Sized};impl String:Size{};impl String:Sized{}`, "duplicate impl of Sized"},
	} {
		t.Run(tc.expr, func(t *testing.T) { reject(t, readAdder+tc.expr, tc.want) })
	}
}
