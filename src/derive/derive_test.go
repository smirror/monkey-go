package derive

import (
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

func TestInspectPublicGraph(t *testing.T) {
	const s Schema = `export struct Box<T> { value: T }
impl Box { get(self) -> T { self.value } }
export enum Event<T> { Done, More(Box<T>, Event<T>) }
export struct Doc { event: Event<i64>, label: Box<String> }
impl Doc { z(self) -> Bool { true } a(self, x:i64) -> i64 { x } }`
	info, d := s.Inspect("Doc")
	if len(d) != 0 {
		t.Fatal(d)
	}
	fields := info.Root.Fields()
	event, label := fields[0].Type, fields[1].Type
	variants := event.Variants()
	box := variants[1].Payload[0]
	if variants[0].Name != "Done" || variants[1].Name != "More" || !types.Equal(event, variants[1].Payload[1]) ||
		box.NominalIdentity() != label.NominalIdentity() || types.Equal(box, label) || !types.Equal(box.Arguments()[0], types.I64) || !types.Equal(label.Fields()[0].Type, types.Text) {
		t.Fatal(info)
	}
	m := info.Methods
	if len(m) != 4 ||
		m[0].Name != "get" || !types.Equal(m[0].Receiver, box) || !types.Equal(m[0].Signature.Arguments()[0], types.I64) ||
		!types.Equal(m[1].Signature.Arguments()[0], types.Text) ||
		m[2].Name != "a" || !types.Equal(m[2].Signature.Parameters()[0].Type, types.I64) || m[3].Name != "z" {
		t.Fatal(m)
	}
	other, d := s.Inspect("Doc")
	if len(d) != 0 || types.Equal(info.Root, other.Root) {
		t.Fatal("identity leaked across sessions", d)
	}
}

func TestInspectDenied(t *testing.T) {
	for _, s := range []Schema{
		`struct P{x:i64}; {}`,
		`export struct P<T>{x:T}`,
		`export struct P{x:Missing}`,
		`struct Secret{}; export struct P{x:Secret}`,
		`struct Secret{}; export enum P{Value(Secret)}`,
		`struct Secret{}; export struct Phantom<T>{}; export struct P{x:Phantom<Secret>}`,
		`struct Secret{}; export struct P{}; impl P { leak(self, x:Secret)->Bool{true} }`,
		`export struct P{}; impl P { id<T>(self,x:T)->T{x} }`,
		`let a=import("outside.mk"); export struct P{}`,
		`let a=import("schema.mk"); export struct P{}`,
	} {
		if info, d := s.Inspect("P"); info.Root != nil || len(d) == 0 || d[0].Span.Source == nil {
			t.Errorf("accepted or unlocated: %s %+v", s, d)
		}
	}
}

const record Schema = `export struct Box<T> { value: T }
export struct Item { id: Box<i64>, label: String, active: Bool }`

const handEquality = `fn hand(a:schema.Item,b:schema.Item)->Bool {
    a.id.value == b.id.value && a.label == b.label && a.active == b.active
}
`

func runBoth(t *testing.T, s Schema, source, want string) {
	t.Helper()
	modules := engine.ModuleOptions{Source: s}
	for name, run := range map[string]func(string, string) engine.Result{
		"interpreter": engine.NewSession(engine.Options{Typed: true, Modules: modules}).Execute,
		"vm":          vmrepl.NewSessionWithModules(vm.Options{}, modules).Execute,
	} {
		r := run("main.mk", source)
		if len(r.Diagnostics) > 0 {
			t.Fatalf("%s: %s\n%s", name, diagnostic.Format(r.Diagnostics[0]), source)
		}
		if r.Value == nil || r.Value.Inspect() != want {
			t.Fatalf("%s: got %v, want %s", name, r.Value, want)
		}
	}
}

func TestEquality(t *testing.T) {
	source, d := record.Equality("Item")
	if len(d) != 0 {
		t.Fatal(d)
	}
	if again, d := record.Equality("Item"); len(d) != 0 || source != again {
		t.Fatal(again, d)
	}
	runBoth(t, record, source+handEquality+`
fn item(n:i64,s:String,b:Bool) { schema.Item{id:schema.Box{value:n},label:s,active:b} }
let x=item(1,"abc",true)
let check = macro(y) { derivedEqual(x,y) == hand(x,y) };
(check(x),check(item(0,"abc",true)),check(item(1,"def",true)),check(item(1,"abc",false)))`, "(true, true, true, true)")
}

func TestEqualityLimits(t *testing.T) {
	var fields []string
	for i := 0; i <= maxFields; i++ {
		fields = append(fields, fmt.Sprintf("x%d:i64", i))
	}
	wide := "export struct P{" + strings.Join(fields, ",") + "}"
	deep := "export struct A0{};"
	for i := 1; i <= maxDepth+1; i++ {
		deep += fmt.Sprintf("export struct A%d{a:A%d,b:A%d};", i, i-1, i-1)
	}
	for _, tc := range []struct {
		schema       Schema
		name, reason string
	}{
		{`export enum P{One}`, "P", "requires a struct"},
		{`export struct P{next:P?}`, "P", "unsupported equality field .next"},
		{record, `Item; print(1)`, "public closed"},
		{Schema(wide), "P", "field limit"},
		{Schema(deep), "A9", "path limit"},
		{Schema(deep), "A13", "traversal limit"},
	} {
		if source, d := tc.schema.Equality(tc.name); source != "" || len(d) == 0 || !strings.Contains(d[0].Message, tc.reason) {
			t.Errorf("%s: expected %s, got %s %+v", tc.name, tc.reason, source, d)
		}
	}
}

func TestGeneratedDiagnostics(t *testing.T) {
	for _, tc := range []struct{ body, reason string }{
		{"fn broken(x:schema.Item)->Bool { x.missing }", "missing"},
		{"fn broken(x:schema.Item)->Bool { x.label }", "Bool"},
		{strings.Repeat("true;", maxNodes), "node limit"},
		{strings.Repeat(" ", maxBytes), "byte limit"},
	} {
		source, d := record.generate("Item", "test", func(string, Info) (string, []diagnostic.Diagnostic) { return tc.body, nil })
		if source != "" || len(d) == 0 || !strings.Contains(d[0].Message, tc.reason) {
			t.Fatal(tc.reason, d)
		}
		if tc.reason == "byte limit" {
			continue
		}
		r := d[0]
		if r.Span.Source.Name != "test.generated.mk" || len(r.Stack) != 1 || r.Stack[0].Name != "derive test for Item" ||
			r.Stack[0].Span.Source.Name != "schema.mk" || r.Stack[0].Span.Start.Line != 2 {
			t.Fatal(diagnostic.Format(r))
		}
		if tc.reason == "missing" && r.Span.Start.Line != 2 {
			t.Fatal(r.Span)
		}
	}
}

func BenchmarkEquality(b *testing.B) {
	b.Run("hand", func(b *testing.B) {
		for b.Loop() {
			s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: record})
			if r := s.Analyze("hand.mk", prelude+handEquality); len(r.Diagnostics) != 0 {
				b.Fatal(r.Diagnostics)
			}
		}
		b.ReportMetric(float64(len(prelude+handEquality)), "source-B")
	})
	b.Run("derive", func(b *testing.B) {
		var source string
		var d []diagnostic.Diagnostic
		for b.Loop() {
			source, d = record.Equality("Item")
			if len(d) != 0 {
				b.Fatal(d)
			}
		}
		b.ReportMetric(float64(len(source)), "source-B")
	})
}
