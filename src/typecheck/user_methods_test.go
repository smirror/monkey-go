package typecheck_test

import "testing"

func TestNominalUserMethodTypes(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"struct P{x:i64}; fn P.value(self){self.x}; new P{x:42}.value()","i64"},
		{"struct P{x:i64}; fn P.shift(mut self,n:i64)->P{self.x+=n;self}; new P{x:1}.shift(41).x","i64"},
		{"struct P{x:f64}; fn P.shift(mut self,n:f64)->P{self.x+=n;self}; new P{x:1}.shift(41).x","f64"},
		{"struct P{x:i64}; type Q=P; fn Q.get(self)->i64{self.x}; new P{x:42}.get()","i64"},
		{"struct P{x:i64}; struct Q{x:String}; fn P.get(self){self.x}; fn Q.get(self){self.x}; new Q{x:\"a\"}.get()","String"},
		{"enum E{A,B(i64)}; fn E.value(self){match self{E.A=>0,E.B(n)=>n}}; E.B(42).value()","i64"},
		{"struct P{x:i64}; fn P.sum(self,n:i64)->i64{if(n==0){self.x}else{n+self.sum(n-1)}}; new P{x:1}.sum(3)","i64"},
		{"struct P{x:i64}; fn P.set(mut self,n:i64)->P{self.x=n;self}; let p=new P{x:1}; p.set(42).x","i64"},
		{"struct P{x:i64}; fn P.value(self)->i64{self.x}; let f=fn(p:P)->i64{p.value()}; f(new P{x:42})","i64"},
		{"struct P{x:i64}; fn P.add(self,n){if(n){self.x}else{0}}; new P{x:42}.add(true)","i64"},
		{"struct P{x:i64}; fn P.toMatrix(self)->Result[Matrix[i64],String]{ok([self.x;])}; let r:Result[Matrix[i64],String]=new P{x:42}.toMatrix(); r","Result[Matrix[i64],String]"},
	} {t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}

func TestUserMethodTypeRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"struct P{x:i64}; fn P.f(){1}","requires self"},
		{"struct P{x:i64}; fn P.f(self:P){1}","requires self"},
		{"struct P{x:i64}; fn P.f(lazy self){1}","must be eager"},
		{"struct P{x:i64}; fn P.f(self,lazy x:i64){1}","must be eager"},
		{"struct P{x:i64}; fn P.f[T](self,x:T){x}","generic method declarations are not supported"},
		{"struct P{x:i64}; fn P.x(self){1}","conflicts with field"},
		{"struct P{x:i64}; fn P.f(self){1}; fn P.f(self){2}","duplicate method"},
		{"struct P{x:i64}; type Q=P; fn P.f(self){1}; fn Q.f(self){2}","duplicate method"},
		{"fn i64.f(self){1}","method receiver requires a declared struct or enum"},
		{"struct P{x:i64}; fn P.f(self){self.x=1}","immutable binding"},
		{"struct P{x:i64}; fn P.f(mut self){self.x=true}","cannot assign Bool to i64"},
		{"struct P{x:i64}; fn P.f(self,n:i64){n}; new P{x:1}.f(true)","cannot assign Bool to i64"},
		{"struct P{x:i64}; fn P.f(self,n:i64){n}; new P{x:1}.f()","wrong number of arguments"},
		{"struct P{x:i64}; fn P.f(self){1}; P.f(new P{x:1})","qualified variant requires a declared enum"},
		{"struct P{x:i64}; fn P.f(self){1}; let f=new P{x:1}.f","unknown field f"},
		{"struct P{x:i64}; fn P.f(self){1}; f(new P{x:1})","identifier not found: f"},
		{"struct P{x:i64}; if(true){fn P.f(self){1}}","method declarations must be direct top-level"},
		{"struct P{x:i64}; fn P.f(self){self.g()}; fn P.g(self){1}","unknown field g"},
		{"struct P{x:i64}; fn P.f(self,n){n}","cannot infer closed method type"},
		{"struct P{x:i64}; fn P.f(self,x:i64,x:i64){1}","duplicate method parameter"},
		{"struct P{x:i64}; fn P.f(self,x:i64){x}; struct Q{f:fn(lazy i64)->i64}; new Q{f:fn(lazy x:i64){x}}.f(1)","read lazy callable field into a binding"},
	} {t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})}
}
