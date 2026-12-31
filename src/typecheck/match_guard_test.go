package typecheck_test

import "testing"

func TestMatchGuardTypes(t *testing.T) {
	checkType(t, "let v:Option<i64>=some(1); match v{Some(x) if x>0=>x,Some(_)=>0,None=>0}", "i64")
	reject(t, "let v:Option<i64>=some(1); match v{Some(x) if x>0=>x,None=>0}", "non-exhaustive")
	reject(t, "match 1{_ if 1=>42,_=>0}", "cannot assign i64 to Bool")
}
