package conformance

import (
	"strings"
	"testing"
)

func TestInlineLengthErasure(t *testing.T) {
	// A false precondition does not add a runtime check or skip the call.
	checkValue(t, `let mut seen=0; fn keep(xs:Array<i64>)->Array<i64>
requires{xs.len()>0} ensures(r){r.len()==xs.len()}
{seen+=1;xs}; (keep([]).len(),seen)`, "(0, 1)")
	for _, source := range []string{
		`fn f(x:String)->Bool requires{x.len()>0}{true}`,
		`fn f(x:HashMap<String,i64>)->Bool requires{x.len()>0}{true}`,
		`struct P{x:i64};method P.len(self){print(1);42};fn f(x:P)->Bool requires{x.len()>0}{true}`,
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, "Array or Tuple") {
			t.Errorf("%s: %v", source, got.Diagnostics)
		}
	}
}
