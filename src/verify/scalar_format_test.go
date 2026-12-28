package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

var formatClaims = []string{
	`fn f(){"猫".format("3s")=="  猫" && "abc".format("1s")=="abc"}`,
	`fn f(){let id=42;id.format("b")=="101010" && id.format("04x")=="002a"}`,
	`fn f(){let id= -42;id.format("05X")=="-002A" && id.format("5o")=="  -52"}`,
	`fn f(){let x= -9223372036854775808; x.format("")=="-9223372036854775808"}`,
	`fn f(){let x=0; x.format("3d")=="  0" && true.format("")=="true" && false.format("")=="false"}`,
	`fn f(){(3.125).format(".2f")=="3.12"}`,
}

func TestScalarFormat(t *testing.T) {
	for _, src := range formatClaims {
		t.Run(src, func(t *testing.T) {
			checkCaseRuntime(t, src+`;f()`)
			checkQuery(t, build(t, src, verify.Options{Function: "f", Prove: true}), verify.Verified)
		})
	}
}

var symbolicFormats = []struct {
	source string
	status verify.Status
}{
	{`fn f(s:String){s.format("s")==s && s.format("")==s}`, verify.Verified},
	{`fn f(s:String){s!="猫" || s.format("3s")=="  猫"}`, verify.Verified},
	{`fn f(s:String){s!="abc" || s.format("1s")==s}`, verify.Verified},
	{`fn f(s:String){s.format("3s")==s}`, verify.Failed},
	{`fn f(b:Bool){(b.format("")=="true")==b}`, verify.Verified},
	{`fn f(i:i64){i!=42 || i.format("04x")=="002a"}`, verify.Verified},
	{`fn f(i:i64){i.format("d")=="1"}`, verify.Failed},
	{`fn f(x:i64){x!=42 || f"value={x}"=="value=42"}`, verify.Verified},
	{`fn f(x:i64){f"value={x}"=="value=42"}`, verify.Failed},
	{`fn f(){(1/0).format("d")=="0"}`, verify.Failed},
}

func TestSymbolicFormats(t *testing.T) {
	for _, tc := range symbolicFormats {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.status)
		})
	}
}

func TestUnsupportedFloatFormat(t *testing.T) {
	r := engine.AnalyzeTypes("format.mk", `fn f(x:f64){x.format(".2f")}`)
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	_, err := verify.Build(r, verify.Options{Function: "f"})
	if err == nil || !strings.Contains(err.Error(), "unsupported symbolic scalar format") {
		t.Fatal(err)
	}
}
