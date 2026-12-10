package typecheck_test

import "testing"

func TestExplicitImplContracts(t *testing.T) {
	for _, tc:=range []struct{source,want string}{
		{readable+genericRead+"struct P{x:i64}; method P.read(self){self.x}; impl P: Reader {}; read(new P{x:42})","i64"},
		{"interface Scaler{scale(self, p1: i64)->i64}; struct P{x:i64}; impl P: Scaler {scale(self,n){self.x*n}}; new P{x:21}.scale(2)","i64"},
		{readable+genericRead+pointReader+"interface Other{read(self)->i64}; impl P: Other {}; fn other[T:Other](x:T){x.read()}; other(new P{x:42})","i64"},
		{readable+genericRead+"struct P{x:i64}; alias Alias=P; impl Alias: Reader {read(self){self.x}}; read(new P{x:42})","i64"},
	}{t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}

func TestExplicitImplRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{readable+genericRead+"struct P{x:i64}; method P.read(self){self.x}; read(new P{x:42})","missing explicit impl"},
		{readable+"struct P{x:i64}; impl P: Reader {}","missing method read"},
		{readable+"struct P{x:i64}; impl P: Reader {other(self){0}}","has no method other"},
		{readable+"struct P{x:i64}; impl P: Reader {read(self,n:i64){n}}","wrong parameter count"},
		{readable+"struct P{x:i64}; impl P: Reader {read(self)->String{\"x\"}}","expected"},
		{readable+pointReader+"impl P: Reader {}","duplicate impl"},
		{readable+pointReader+"alias Alias=P; impl Alias: Reader {}","duplicate impl"},
		{"struct P{x:i64}; impl P: Missing {}","unknown interface constraint"},
		{readable+"impl i64: Reader {}","impl receiver requires"},
		{readable+"struct P{x:i64}; if(true){impl P: Reader {read(self){self.x}}}","type declarations must be direct top-level"},
		{readable+genericRead+pointReader+"interface Other{read(self)->i64}; fn other[T:Other](x:T){x.read()}; other(new P{x:42})","missing explicit impl"},
		{readable+genericRead+"interface Other{read(self)->i64}; fn relay[T:Other](x:T){read(x)}","cannot infer a type satisfying interface"},
		{readable+genericRead+"interface Other{read(self)->i64}; let f:fn[T:Other](T)->i64=read","cannot assign"},
	}{t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})}
}
