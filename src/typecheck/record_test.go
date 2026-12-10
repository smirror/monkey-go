package typecheck_test

import "testing"

func TestNominalRecordTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"struct P{x:i64}; new P{x:1}","P"},
		{"struct P{x:f64}; let p=new P{x:42}; p.x","f64"},
		{"alias Id=i64; struct User{id:Id,name:String}; let u:User=new User{name:\"x\",id:42}; u.id","i64"},
		{"struct P{x:i64}; alias Q=P; let p:P=new Q{x:42}; p.x","i64"},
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
		{"struct P{x:P}","cannot construct a finite value"},
		{"struct P{x:i64}; new P{}","missing field x"},
		{"struct P{x:i64}; new P{x:1,y:2}","unknown field y"},
		{"struct P{x:i64}; new P{x:1,x:2}","duplicate initializer"},
		{"struct P{x:i64}; new P{x:true}","cannot assign Bool to i64"},
		{"struct P{x:i64}; new P{x:1}.y","unknown field y"},
		{"1.x","unknown field x"},
		{"new i64{}","record construction requires a declared struct"},
		{"new Missing{}","unknown or unsupported type"},
		{"struct P{x:i64}; struct Q{x:i64}; let q:Q=new P{x:1};","cannot assign P to Q"},
		{"struct P{x:i64}; let mut p=new P{x:1}; p.x=true","cannot assign Bool to i64"},
		{"if (true){struct P{x:i64}}","type declarations must be direct top-level statements"},
		{"struct P{x:i64}; {new P{x:1}:42}","must be hashable"},
		{"(1+true).x","operator + is not defined"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}

func TestRecordFieldUpdateTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"struct P{x:i64}; let mut p=new P{x:1}; p.x=42", "i64"},
		{"struct P{x:f64}; let mut p=new P{x:1}; p.x=42", "f64"},
		{"struct P{x:i64}; struct Q{p:P}; let mut q=new Q{p:new P{x:1}}; q.p.x+=2; q", "Q"},
		{"struct P{x:i64}; let mut a=[new P{x:1}]; a[0].x=42", "i64"},
		{"struct P{xs:Array[i64]}; let mut p=new P{xs:[1]}; p.xs[0]=42", "i64"},
		{"struct P{x:i64}; let mut m=[new P{x:1};]; m[0,0].x=42", "i64"},
		{"struct P{x:i64}; let mut h:HashMap[String,P]={}; h[\"p\"]=new P{x:1}; h[\"p\"].x=42", "i64"},
		{"struct P{x:i64}; let f=fn(mut p:P)->P{p.x+=1;p}; f(new P{x:1})", "P"},
		{"struct P{x:i64}; alias Alias=P; let mut p:Alias=new P{x:1}; p.x=42", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestRecordFieldUpdateRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"struct P{x:i64}; let p=new P{x:1}; p.x=42", "immutable binding"},
		{"struct P{x:i64}; let mut p=new P{x:1}; p.y=42", "unknown field y"},
		{"struct P{x:i64}; let mut p=new P{x:1}; p.x.y=42", "cannot update field y on i64"},
		{"struct P{x:i64}; let mut r=ref(new P{x:1}); r.x=42", "cannot update field x on Ref"},
		{"struct P{x:i64}; let mut a=[new P{x:1}]; a[0].x+=2.0", "cannot assign f64 to i64"},
		{"struct P{x:i64}; let mut m=[new P{x:1};]; m[0].x=42", "exactly two coordinates"},
		{"struct P{x:i64}; new P{x:1}.x=42", "left side of assignment must be an identifier"},
		{"struct P{x:i64}; let p=fn()->P{new P{x:1}}; p().x=42", "left side of assignment must be an identifier"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
