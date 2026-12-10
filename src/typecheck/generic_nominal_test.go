package typecheck_test

import "testing"

func TestGenericNominalTypes(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"struct Box[T]{value:T}; new Box[i64]{value:42}","Box[i64]"},
		{"struct Box[T]{value:T}; new Box{value:42}","Box[i64]"},
		{"struct Box[T]{value:T}; let b:Box[u8]=new Box{value:255}; b.value","u8"},
		{"struct Box[T]{value:T}; alias B=Box[i64]; let b:B=new Box[i64]{value:42}; b.value","i64"},
		{"struct Box[T]{value:T}; struct Nested[T]{box:Box[T]}; new Nested{box:new Box{value:42}}","Nested[i64]"},
		{"struct Pair[A,B]{a:A,b:B}; new Pair{a:42,b:true}","Pair[i64,Bool]"},
		{"struct Box[T]{value:T}; fn get[T](b:Box[T]){b.value}; (get(new Box{value:42}),get(new Box{value:\"x\"}))","Tuple[i64,String]"},
		{"struct Box[T]{value:T}; let mut b=new Box{value:1}; b.value=42; b","Box[i64]"},
		{"enum Choice[T]{Empty,Value(T)}; Choice.Value(42)","Choice[i64]"},
		{"enum Choice[T]{Empty,Value(T)}; Choice[i64].Value(42)","Choice[i64]"},
		{"enum Choice[T]{Empty,Value(T)}; let x:Choice[u8]=Choice.Empty; x","Choice[u8]"},
		{"enum Choice[T]{Empty,Value(T)}; match Choice.Value(42){Choice[i64].Empty=>0,Choice[i64].Value(x)=>x}","i64"},
		{"enum Choice[T]{Empty,Value(T)}; alias IntChoice=Choice[i64]; match IntChoice.Value(42){IntChoice.Empty=>0,Choice[i64].Value(x)=>x}","i64"},
		{"struct Box[T]{value:T}; method Box[i64].get(self){self.value}; new Box{value:42}.get()","i64"},
		{"interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl Box[i64]: Reader {read(self){self.value}}; fn read[T:Reader](x:T){x.read()}; read(new Box{value:42})","i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}

func TestGenericNominalRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"struct Box[T]{value:T}; let b:Box=new Box{value:1}","invalid type arguments for Box"},
		{"struct Box[T]{value:T}; new Box[i64,Bool]{value:1}","invalid type arguments for Box"},
		{"struct Box[T]{value:T}; new Box[i64]{value:true}","cannot assign Bool to i64"},
		{"struct Box[T]{value:T}; let b:Box[i64]=new Box[String]{value:\"s\"}","cannot assign Box[String] to Box[i64]"},
		{"struct Box[T]{value:T}; struct Other[T]{value:T}; fn f[T](x:Box[T]){x.value}; f(new Other{value:42})","cannot assign"},
		{"struct Box[T]{value:T}; struct Box{}","duplicate or reserved type name"},
		{"struct Box[T]{value:T}; alias Box=i64","duplicate or reserved type name"},
		{"struct Box[T]{value:T}; fn f[Box](x:Box){x}","invalid or reserved type parameter"},
		{"struct Box[T]{value:Missing}","unknown or unsupported type"},
		{"struct Box[T]{value:Box[T]}","recursive generic nominal types are not supported yet"},
		{"struct Box[T]{value:HashMap[T,i64]}","HashMap key type must be hashable"},
		{"interface Reader{read(self)->i64}; struct Box[T:Reader]{value:T}","cannot have interface bounds yet"},
		{"struct Marker[T]{}; new Marker{}","requires a concrete runtime type"},
		{"struct Box[T]{value:T}; fn make[T](x:T)->Box[T]{new Box[T]{value:x}}","requires a concrete runtime type"},
		{"struct Box[T]{value:T}; fn make(x){new Box{value:x}}","requires a concrete runtime type"},
		{"enum Choice[T]{Empty,Value(T)}; Choice.Empty","requires a concrete runtime type"},
		{"enum Choice[T]{Empty,Value(T)}; match Choice.Value(42){Choice.Empty=>0,_=>1}","invalid type arguments for Choice"},
		{"enum Choice[T]{Empty,Value(T)}; match Choice.Value(42){Choice[String].Empty=>0,_=>1}","unreachable or incompatible"},
		{"enum Choice[T]{Empty,Value(T)}; fn f[T](x:Choice[T]){match x{Choice[T].Empty=>true,Choice[T].Value(v)=>true}}","requires a concrete runtime type"},
		{"interface Reader{read(self)->i64}; struct Box[T]{value:T}; impl Box[i64]: Reader {read(self){self.value}}; fn read[T:Reader](x:T){x.read()}; read(new Box{value:true})","missing explicit impl"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
