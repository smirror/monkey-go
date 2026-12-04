package typecheck_test

import "testing"

func TestNominalRecordTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"struct P{x:i64}; new P{x:1}","P"},
		{"struct P{x:f64}; let p=new P{x:42}; p.x","f64"},
		{"type Id=i64; struct User{id:Id,name:String}; let u:User=new User{name:\"x\",id:42}; u.id","i64"},
		{"struct P{x:i64}; type Q=P; let p:P=new Q{x:42}; p.x","i64"},
		{"struct P{x:i64}; struct Q{p:P}; let q=new Q{p:new P{x:42}}; q.p.x","i64"},
		{"struct Empty{}; new Empty{}","Empty"},
		{"struct P{x:i64}; let f=fn(p:P)->i64{p.x}; f(new P{x:42})","i64"},
		{"struct P{x:i64}; struct Q{x:i64}; new P{x:1}==new Q{x:1}","Bool"},
		{"struct P{xs:Array[i64]}; let p=new P{xs:[]}; p.xs","Array[i64]"},
		{"struct P{x:i64}; let f=fn()->i64{new P{x:if (true){return 42;} else {0}}; 0}; f()","i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}

func TestNominalRecordRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"struct P{x:i64}; struct P{x:i64}","duplicate or reserved type name"},
		{"struct P{x:i64,x:Bool}","duplicate or empty struct field"},
		{"struct P{x:Missing}","unknown or unsupported type"},
		{"struct P{x:P}","unknown or unsupported type"},
		{"struct P{x:i64}; new P{}","missing field x"},
		{"struct P{x:i64}; new P{x:1,y:2}","unknown field y"},
		{"struct P{x:i64}; new P{x:1,x:2}","duplicate initializer"},
		{"struct P{x:i64}; new P{x:true}","cannot assign Bool to i64"},
		{"struct P{x:i64}; new P{x:1}.y","unknown field y"},
		{"1.x","unknown field x"},
		{"new i64{}","record construction requires a declared struct"},
		{"new Missing{}","unknown or unsupported type"},
		{"struct P{x:i64}; struct Q{x:i64}; let q:Q=new P{x:1};","cannot assign P to Q"},
		{"struct P{x:i64}; let mut p=new P{x:1}; p.x=2","left side of assignment must be an identifier"},
		{"if (true){struct P{x:i64}}","type declarations must be direct top-level statements"},
		{"struct P{x:i64}; {new P{x:1}:42}","must be hashable"},
		{"(1+true).x","operator + is not defined"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
