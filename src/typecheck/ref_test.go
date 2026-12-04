package typecheck_test

import "testing"

func TestReferenceTypes(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"ref(42)","Ref[i64]"},
		{"let r:Ref[f64]=ref(1); read_ref(r)","f64"},
		{"let r:Ref[Option[i64]]=ref(none()); write_ref(r,some(42)); read_ref(r)","Option[i64]"},
		{"let r:Ref[i64|String]=ref(1); write_ref(r,\"text\"); read_ref(r)","Union[String,i64]"},
		{"let r=ref(1); let a=r; write_ref(a,42)","Unit"},
		{"let f=fn[T](x:T)->Ref[T]{ref(x)}; read_ref(f(42))","i64"},
		{"let f=fn[T](r:Ref[T],x:T)->Unit{write_ref(r,x)}; let r=ref(1); f(r,42); read_ref(r)","i64"},
		{"let r=ref(ref(42)); read_ref(read_ref(r))","i64"},
		{"ref(1)==ref(1)","Bool"},
		{"let f=fn()->i64{ref(if (true){return 42;} else {return 1;}); 0}; f()","i64"},
		{"let f=fn()->i64{read_ref(if (true){return 42;} else {return 1;}); 0}; f()","i64"},
		{"let f=fn()->i64{let r=ref(1); write_ref(r,if (true){return 42;} else {return 1;}); 0}; f()","i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}

func TestReferenceTypeRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"let r=ref(1); write_ref(r,\"bad\")","cannot assign String to i64"},
		{"let r=ref(1); let s:Ref[i64|String]=r;","cannot assign Ref"},
		{"let r=ref(none()); write_ref(r,some(1))","cannot assign"},
		{"let r=ref(1); r=ref(2)","immutable binding"},
		{"read_ref(1)","read_ref requires Ref"},
		{"write_ref(1,2)","write_ref requires Ref"},
		{"ref(1+true)","operator + is not defined"},
		{"{ref(1):42}","must be hashable"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
