package typecheck_test

import "testing"

func TestNominalUserMethodTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"struct P{x:i64}; method P.value(self){self.x}; P{x:42}.value()", "i64"},
		{"struct P{x:i64}; method P.shift(mut self,n:i64)->P{self.x+=n;self}; P{x:1}.shift(41).x", "i64"},
		{"struct P{x:f64}; method P.shift(mut self,n:f64)->P{self.x+=n;self}; P{x:1}.shift(41).x", "f64"},
		{"struct P{x:i64}; method P.get(self)->i64{self.x}; P{x:42}.get()", "i64"},
		{"struct P{x:i64}; struct Q{x:String}; method P.get(self){self.x}; method Q.get(self){self.x}; Q{x:\"a\"}.get()", "String"},
		{"enum E{A,B(i64)}; method E.value(self){match self{E.A=>0,E.B(n)=>n}}; E.B(42).value()", "i64"},
		{"struct P{x:i64}; method P.sum(self,n:i64)->i64{if(n==0){self.x}else{n+self.sum(n-1)}}; P{x:1}.sum(3)", "i64"},
		{"struct P{x:i64}; method P.set(mut self,n:i64)->P{self.x=n;self}; let p=P{x:1}; p.set(42).x", "i64"},
		{"struct P{x:i64}; method P.value(self)->i64{self.x}; let f=fn(p:P)->i64{p.value()}; f(P{x:42})", "i64"},
		{"struct P{x:i64}; method P.add(self,n){if(n){self.x}else{0}}; P{x:42}.add(true)", "i64"},
		{"struct P{x:i64}; method P.toMatrix(self)->Result<Matrix<i64>,String>{ok([self.x;])}; let r:Result<Matrix<i64>,String>=P{x:42}.toMatrix(); r", "Result<Matrix<i64>,String>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestBoundMethodTypes(t *testing.T) {
	const decl = "struct P{x:i64}; method P.f(self){1}; method P.id<T>(self,x:T)->T{x}; let p=P{x:1};"
	checkType(t, decl+"let f=p.f; f()", "i64")
	checkType(t, decl+"let f:fn(String)->String=p.id; f", "fn(String)->String")
	checkType(t, decl+"[1,2].map(p.id)", "Array<i64>")
	checkType(t, decl+"let f=p.id; f", "fn<T>(T)->T")
	checkType(t, decl+"let f=p.id; f(42);f(true)", "Bool")
	checkType(t, decl+"struct T{z:i64};let f=p.id; f(42);f(true)", "Bool")
	checkType(t, "enum E{A,B}; method E.value(self){1}; let f=E.A.value;f()", "i64")
	checkType(t, "interface R{read(self)->i64};fn read<T:R>(v:T)->fn()->i64{v.read};()", "Unit")
}

func TestUserMethodTypeRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"struct P{x:i64}; method P.f(){1}", "requires self"},
		{"struct P{x:i64}; method P.f(self:P){1}", "requires self"},
		{"struct P{x:i64}; method P.f(lazy self){1}", "must be eager"},
		{"struct P{x:i64}; method P.f(self,lazy x:i64){1}", "must be eager"},
		{"struct P{x:i64}; method P.x(self){1}", "conflicts with field"},
		{"struct P{x:i64}; method P.f(self){1}; method P.f(self){2}", "duplicate method"},
		{"struct P{x:i64}; method P.f(self){1}; method P.f(self){2}", "duplicate method"},
		{"method i64.f(self){1}", "method receiver requires a declared struct or enum"},
		{"struct P{x:i64}; method P.f(self){self.x=1}", "immutable binding"},
		{"struct P{x:i64}; method P.f(mut self){self.x=true}", "cannot assign Bool to i64"},
		{"struct P{x:i64}; method P.f(self,n:i64){n}; P{x:1}.f(true)", "cannot assign Bool to i64"},
		{"struct P{x:i64}; method P.f(self,n:i64){n}; P{x:1}.f()", "wrong number of arguments"},
		{"struct P{x:i64}; method P.f(self){1}; P.f(P{x:1})", "qualified variant requires a declared enum"},
		{"struct P{x:i64}; method P.f(self){1}; let f=P{x:1}.f;f(1)", "wrong number"},
		{"struct P{x:i64}; method P.f(self,n:i64){n}; let f=P{x:1}.f;f(true)", "cannot assign Bool to i64"},
		{"struct P{x:i64}; method P.f(self){1}; let g=P{x:1}.g", "unknown field g"},
		{"struct P{x:i64}; method P.id<T>(self,x:T)->T{x}; let f:fn(i64)->i64=P{x:1}.id;f(true)", "cannot assign Bool to i64"},
		{"struct P{x:i64}; method P.id<T>(self,x:T)->T{x}; let f=P{x:1}.id;f<i64>(true)", "cannot assign Bool to i64"},
		{"struct P{x:i64};method P.f<T>(self,x:T)->T{let g=self.f;g(x)}", "recursive generic methods"},
		{"interface Read{read(self)->i64};struct P{x:i64};method P.run<T:Read>(self,x:T)->i64{x.read()};let f=P{x:1}.run;f(1)", "does not satisfy interface Read"},
		{"struct P{x:i64}; fn f(p:P){p.x}; let g=P{x:1}.f", "unknown field f"},
		{"struct P{x:i64}; let g=P{x:1}.f; method P.f(self){1}", "unknown field f"},
		{"interface R{read(self)->i64};fn bind(p:dyn R){p.hidden}", "unknown field hidden"},
		{"interface R{read(self)->i64};struct Box<T>{v:T};method<T:R> Box<T>.get(self){self.v.read()};let f=Box{v:0}.get", "does not satisfy interface R"},
		{"struct P{x:i64}; method P.f(self){1}; f(P{x:1})", "identifier not found: f"},
		{"struct P{x:i64}; if(true){method P.f(self){1}}", "method declarations must be direct top-level"},
		{"struct P{x:i64}; method P.f(self){self.g()}; method P.g(self){1}", "unknown field g"},
		{"struct P{x:i64}; method P.f(self,n){n}", "cannot infer closed method type"},
		{"struct P{x:i64}; method P.f(self,x:i64,x:i64){1}", "duplicate method parameter"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestTypedMethodReceiver(t *testing.T) {
	const decl = "struct Pt { x: i64 }; interface I { get(self) -> i64 }; "
	for _, source := range []string{
		"method Pt.get(self: Pt) { self.x }",
		"impl Pt: I { get(mut self: Pt) -> i64 { self.x } }",
	} {
		reject(t, decl+source, "without a type annotation")
	}
}
