package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestMacroPrecondition(t *testing.T) {
	source := `
		macro twice(x) quote { let x=2; x*unquote(x) }
		fn fits(x:i64){x>=-4611686018427387904 && x<=4611686018427387903}
		fn same(x:i64){twice(x)==x+x}
	`
	checkQuery(t, build(t, source, verify.Options{Function: "same", Prove: true, Requires: "fits"}), verify.Verified)
	checkQuery(t, build(t, source, verify.Options{Function: "same", Prove: true}), verify.Failed)
}

func TestMacroVerification(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`macro pass(x){x}; fn f(x:i64){pass(x)==x}`, verify.Verified},
		{`macro pair(x) quote { let x=7;(x,unquote(x)) }; fn f(x:i64){pair(x)==(7,x)}`, verify.Verified},
		{`macro pair(x) quote { let x=7;(x,unquote(x)) }; fn f(x:i64){pair(x)==(7,7)}`, verify.Failed},
		{`macro sub(a,b) quote {unquote(a)-unquote(b)}; macro zero(x){sub(x,x)}; fn f(x:i64){zero(x)==0}`, verify.Verified},
		{`macro nothing() quote {}; fn f(){nothing()==()}`, verify.Verified},
		{`macro always(x) quote {true}; fn f(n:i64){always(1/n)}`, verify.Verified},
		{`macro check(x) quote {let value=1/unquote(x);true};fn f(x:i64){check(x)}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}
