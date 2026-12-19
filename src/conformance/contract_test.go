package conformance

import (
	"bytes"
	"monkey-go/src/engine"
	"slices"
	"strings"
	"testing"
)

func TestContractErasure(t *testing.T) {
	const header = "fn inc(x:i64)->i64 "
	const clauses = "requires {false} ensures(r) {r == x}"
	const body = "{let y = x+1; y}"
	const contracted = header + clauses + body
	checkValue(t, contracted+";inc(41)", "42")
	failed := compareChecked(t, contracted+";inc(9223372036854775807)")
	if len(failed.Diagnostics) != 1 || !strings.Contains(failed.Diagnostics[0].Message, "integer overflow") {
		t.Fatal(failed)
	}
	checkContractErasure(t, header+body, contracted)
}

func TestOptionContractErasure(t *testing.T) {
	const header = "fn f(x:i64)->Option[i64]"
	const body = "{[0].get(x)}"
	const contracted = header + " ensures(r){r.isSome() && r.unwrapOr(1/0)==0}" + body
	checkValue(t, contracted+";f(-1)", "Some(0)")
	checkValue(t, contracted+";f(1)", "None")
	checkContractErasure(t, header+body, contracted)
}

func checkContractErasure(t *testing.T, plain, contracted string) {
	t.Helper()
	a := compilePerformance(t, engine.AnalyzeTypes("a.mk", plain))
	b := compilePerformance(t, engine.AnalyzeTypes("b.mk", contracted))
	if !bytes.Equal(a.Code, b.Code) || !slices.Equal(a.Constants, b.Constants) {
		t.Fatal("contract changed the emitted program")
	}
	if a.Functions[0].Slots != b.Functions[0].Slots {
		t.Fatal("contract changed the number of local slots")
	}
}
