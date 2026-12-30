package engine

import "testing"

func TestTypedOptionPropagationAndEvaluationOrder(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut n=0; let f=fn(x:Option<i64>)->Option<i64>{let v=x?;n+=1;some(v+1)};f(some(41))", "Some(42)")
	executeTypedWant(t, s, "f(none())", "None")
	executeTypedWant(t, s, "n", "1")
	executeTypedWant(t, s, "let next=fn()->Option<i64>{n+=1;some(41)};let g=fn()->Option<i64>{some(next()?+1)};g()", "Some(42)")
	executeTypedWant(t, s, "n", "2")
}

func TestTypedResultPropagationAndNestedBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let f=fn(x:Result<i64,String>)->Result<i64,String>{ok(x?+1)};f(ok(41))", "Ok(42)")
	executeTypedWant(t, s, "f(err(\"missing\"))", "Err(missing)")
	executeTypedWant(t, s, "let g=fn()->Option<i64>{let inner=fn()->Option<i64>{none()?;some(1)};inner();some(42)};g()", "Some(42)")
	typedFailureWant(t, s, "let h=fn()->Result<i64,String>{ok(ok(1/0)?)};h()", "division by zero")
}

func TestPropagationInsideLoopMatchAndMacro(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<i64>{for i in [1,2]{x?;};some(42)};f(none())", "None")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<i64>{match true{true=>some(x?),false=>some(0)}};f(some(42))", "Some(42)")
	executeTypedWant(t, s, "let take=macro(x){x?};let g=fn(x:Option<i64>)->Option<i64>{some(take(x))};g(none())", "None")
}

func TestPropagationWithRecordAndOption(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct Box{value:Option<i64>};", "()")
	executeTypedWant(t, s, "let f=fn(b:Box)->Option<i64>{some(b.value?+1)}; f(Box{value:some(41)})", "Some(42)")
	executeTypedWant(t, s, "f(Box{value:none()})", "None")
	executeTypedWant(t, s, "let g=fn(x:Option<i64>)->Option<i64>{let b=Box{value:some(x?)}; b.value}; g(some(42))", "Some(42)")
	executeTypedWant(t, s, "g(none())", "None")
}
