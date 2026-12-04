package typecheck_test

import "testing"

func TestReferenceTypes(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"ref(42)","Ref[i64]"},
		{"let r:Ref[f64]=ref(1); r.read()","f64"},
		{"let r:Ref[Option[i64]]=ref(none()); r.write(some(42)); r.read()","Option[i64]"},
		{"let r:Ref[i64|String]=ref(1); r.write(\"text\"); r.read()","Union[String,i64]"},
		{"let r=ref(1); let a=r; a.write(42)","Unit"},
		{"let f=fn[T](x:T)->Ref[T]{ref(x)}; f(42).read()","i64"},
		{"let f=fn[T](r:Ref[T],x:T)->Unit{r.write(x)}; let r=ref(1); f(r,42); r.read()","i64"},
		{"let r=ref(ref(42)); r.read().read()","i64"},
		{"ref(1)==ref(1)","Bool"},
		{"let f=fn()->i64{ref(if (true){return 42;} else {return 1;}); 0}; f()","i64"},
		{"let f=fn()->i64{(if (true){return 42;} else {return 1;}).read(); 0}; f()","i64"},
		{"let f=fn()->i64{let r=ref(1); r.write(if (true){return 42;} else {return 1;}); 0}; f()","i64"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}

func TestReferenceTypeRejections(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"let r=ref(1); r.write(\"bad\")","cannot assign String to i64"},
		{"let r=ref(1); let s:Ref[i64|String]=r;","cannot assign Ref"},
		{"let r=ref(none()); r.write(some(1))","cannot assign"},
		{"let r=ref(1); r=ref(2)","immutable binding"},
		{"(1).read()","read_ref requires Ref"},
		{"(1).write(2)","write_ref requires Ref"},
		{"ref(1+true)","operator + is not defined"},
		{"{ref(1):42}","must be hashable"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
