package conformance

import (
	"os"
	"strings"
	"testing"
)

func orderSource(t *testing.T, name string) string {
	t.Helper()
	source, err := os.ReadFile("../../examples/validated-order/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func TestValidatedOrder(t *testing.T) {
	runCheckedCase(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"order.mk": orderSource(t, "order.mk"),
	}, Steps: []Step{
		{File: "main.mk", Source: orderSource(t, "main.mk"), Want: Outcome{
			Value: &Value{"UNIT", "()"}, Stdout: "Ok(42)\nErr(invalid_quantity)\n",
		}},
		{File: "limits.mk", Source: `fn price(q:i64, p:i64) { quote(order.Raw{quantity:q, unitCents:p}) }
			(price(-1,0), price(1,-1), price(1,0), price(1,9223372036854775807), price(2,4611686018427387904))`,
			Want: Outcome{Value: &Value{"TUPLE", "(Err(invalid_quantity), Err(negative_price), Ok(0), Ok(9223372036854775807), Err(total_overflow))"}}},
	}})
}

func TestValidatedOrderRequiresChecking(t *testing.T) {
	c := Case{Name: t.Name(), Modules: map[string]string{"order.mk": orderSource(t, "order.mk")}, Steps: []Step{
		{File: "main.mk", Source: `import("order.mk")`, Want: Outcome{Diagnostics: []Diagnostic{{
			Kind: "runtime", Message: "type declarations require static checking", Location: Location{"order.mk", 1, 8},
			Stack: []Frame{{"import", Location{"main.mk", 1, 1}}},
		}}}},
	}}
	if err := c.Run(interpreter); err != nil {
		t.Fatal(err)
	}
}

func expectOrderValue(t *testing.T, got Outcome, want string) {
	t.Helper()
	if len(got.Diagnostics) != 0 {
		t.Fatal(got.Diagnostics)
	}
	if got.Value == nil || got.Value.Inspect != want {
		t.Fatalf("want %s, got %+v", want, got)
	}
}

func expectOrderRejection(t *testing.T, got Outcome, kind, message string) {
	t.Helper()
	if got.Stdout != "" {
		t.Fatalf("rejected input ran: %s", got.Stdout)
	}
	if len(got.Diagnostics) == 0 {
		t.Fatalf("missing %s rejection: %s", kind, message)
	}
	d := got.Diagnostics[0]
	if d.Kind != kind || !strings.Contains(d.Message, message) {
		t.Errorf("want %s: %s, got %+v", kind, message, d)
	}
}

func TestValidatedOrderBoundary(t *testing.T) {
	// Keep both sessions alive: aliases, macro definitions and the successful
	// Result must survive intervening rejected REPL submissions.
	run := checkedPair(t, Case{Name: t.Name(), Modules: map[string]string{
		"order.mk":   orderSource(t, "order.mk"),
		"forward.mk": `let o=import("./order.mk"); {"check":o.validate, "use":o.total}`,
		"fake.mk": `let o=import("order.mk"); enum Seal{Checked(o.Raw)}; type Validated Seal
			export fn forge(x:o.Raw){Validated(Seal.Checked(x))}`,
		"bypass.mk": `let o=import("order.mk"); export fn forge(x:o.Raw){o.Validated(x)}`,
	}})
	setup := run(Step{File: "setup.mk", Source: `let order=import("order.mk"); let alias=order
		let api=import("forward.mk"); let mut raw=order.Raw{quantity:2,unitCents:21}
		let saved:Result<alias.Validated,String>=api.check(raw)
		fn id<T>(x:T)->T{x}
		macro consume(x){api.use(x)}
		raw.quantity=0; api.check(raw)`})
	expectOrderValue(t, setup, "Err(invalid_quantity)")
	alias := run(Step{File: "alias.mk", Source: `alias Copy = order.Validated`})
	if len(alias.Diagnostics) != 1 {
		t.Fatal(alias.Diagnostics)
	}
	expectOrderRejection(t, alias, "syntax", "alias declarations were removed")
	for _, tc := range []struct{ source, want string }{
		{`order.total(raw)`, "cannot assign Raw to Validated"},
		{`order.total(saved)`, "cannot assign Result<Validated,String> to Validated"},
		{`alias.Validated(raw)`, "cannot convert Raw to Validated"},
		{`let fake:order.Validated=42`, "cannot assign i64 to Validated"},
		{`order.Validated{quantity:1,unitCents:1}`, "record construction requires a declared struct"},
		{`order.Seal.Checked(raw)`, "unknown field Seal"},
		{`enum Seal{Checked(order.Raw)}; order.Validated(Seal.Checked(raw))`, "cannot convert Seal to Validated"},
		{`order.total(import("fake.mk").forge(raw))`, "cannot assign Validated to Validated"},
		{`import("bypass.mk")`, "cannot convert Raw to Validated"},
		{`type Copy alias.Validated; Copy(raw)`, "cannot convert Raw to Copy"},
		{`id<order.Validated>(raw)`, "cannot assign Raw to Validated"},
		{`api.use(id(raw))`, "cannot assign Raw to Validated"},
		{`consume(raw)`, "cannot assign Raw to Validated"},
		{`let mut copy=saved; copy=ok(raw)`, "cannot assign Raw to Validated"},
		{`if let Ok(v)=saved { v.quantity }`, "unknown field quantity"},
		{`if let Ok(v)=saved { let mut copy=v; copy.quantity=0 }`, "cannot update field quantity on Validated"},
		{`if let Ok(v)=saved { let mut a=[v]; a[0].unitCents+=1 }`, "cannot update field unitCents on Validated"},
		{`if let Ok(v)=saved { let mut seal=underlying(v); seal.quantity=0 }`, "cannot update field quantity on Seal"},
		{`if let Ok(v)=saved { underlying(underlying(v)) }`, "underlying requires an independent type"},
		{`if let Ok(v)=saved { match underlying(v) { order.Seal.Checked(x)=>x } }`, "no exported type Seal"},
		{`if let Ok(v)=saved { let order.Raw{quantity}=v }`, "struct destructuring requires Raw"},
	} {
		got := run(Step{File: "reject.mk", Source: `print("ran");` + tc.source})
		expectOrderRejection(t, got, "type", tc.want)
	}
	got := run(Step{File: "copy.mk", Source: `match saved {
		Ok(v) => { let copy=id(v); consume(copy)+order.total(alias.Validated(underlying(v))) },
		Err(_) => 0,
	}`})
	expectOrderValue(t, got, "84")
}
