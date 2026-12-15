package typecheck_test

import "testing"

func TestUnfoldTypes(t *testing.T) {
	checkType(t, `Iterator.unfold(0, fn(n){some((string(n),n+1))})`, "Iterator[String]")
	checkType(t, `Iterator[i64].unfold(true, fn(flag){none()})`, "Iterator[i64]")
	checkType(t, `"ab".iter()`, "Iterator[String]")
	reject(t, `Iterator.unfold(0, fn(n){some((n,"bad"))})`, "cannot assign String to i64")
	reject(t, `Iterator[Bool].unfold(0, fn(n){some((n,n))})`, "cannot assign i64 to Bool")
	reject(t, `Iterator[i64,i64].unfold(0,fn(n){some((n,n))})`, "invalid type arguments for Iterator")
	reject(t, `Iterator.unfold(0, 42)`, "callback must be a function of arity 1")
	reject(t, `let f=Iterator.unfold`, "requires a seed and a step")
}

func TestIteratorTypes(t *testing.T){
	checkType(t,"[1,2].iter().map(fn(x){string(x)}).filter(fn(x){x.len()>0})","Iterator[String]")
	checkType(t,"range(10).iter().take(2).collect()","Array[i64]")
	reject(t,"[1].iter().filter(fn(x){x})","cannot assign i64 to Bool")
	reject(t,"[1].collect()","collect requires Iterator")
}

func TestStreamUseInference(t *testing.T) {
	checkType(t, `input_stream().use(fn(s){s.next()})`, "Result[Option[String],String]")
	checkType(t, `let x:Result[i64,String]=input_stream().use(fn(s){err("bad")});x`, "Result[i64,String]")
	checkType(t, `input_stream().map(fn(s){s.len()}).use(fn(lines){lines.collect()})`, "Result[Array[i64],String]")
	reject(t, `[1].iter().use(fn(x){ok(1)})`, "use requires Stream")
	reject(t, `input_stream().use(fn(s){err(42)})`, "cannot assign i64 to String")
}
