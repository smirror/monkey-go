package evaluator

import "testing"

func TestMatchGuardEvaluation(t *testing.T) {
	testIntegerObject(t, evalOperatorInput(t, "let mut n=0; match some(42){None if (n+=100)==100=>0,Some(x) if (n+=1)==0=>0,Some(x)=>x}; n"), 1)
	testIntegerObject(t, evalOperatorInput(t, "let f=fn(){match 1{_ if if(true){return 42}else{false}=>0,_=>0};0};f()"), 42)
	checkOperatorError(t, "match 1{_ if 1=>42,_=>0}", "match guard must be Bool")
}
