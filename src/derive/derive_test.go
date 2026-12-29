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
	box := checkEvent(t, event)
	if box.NominalIdentity() != label.NominalIdentity() || types.Equal(box, label) {
		t.Fatalf("expected two distinct applications of Box: %s, %s", box, label)
	}
	checkType(t, box.Arguments()[0], types.I64)
	checkType(t, label.Fields()[0].Type, types.Text)
	checkMethods(t, info.Methods, box, label)
	other, d := s.Inspect("Doc")
	if len(d) != 0 || types.Equal(info.Root, other.Root) {
		t.Fatal("identity leaked across sessions", d)
	}
}

func checkType(t *testing.T, got, want *types.Type) {
	t.Helper()
	if !types.Equal(got, want) {
		t.Fatalf("got type %s, want %s", got, want)
	}
}

func checkEvent(t *testing.T, event *types.Type) *types.Type {
	t.Helper()
	variants := event.Variants()
	if len(variants) != 2 || len(variants[1].Payload) != 2 {
		t.Fatalf("unexpected Event layout: %+v", variants)
	}
	if variants[0].Name != "Done" || variants[1].Name != "More" {
		t.Fatalf("unexpected variant order: %+v", variants)
	}
	checkType(t, variants[1].Payload[1], event)
	return variants[1].Payload[0]
}

func checkMethods(t *testing.T, m []types.ModuleMethod, box, label *types.Type) {
	t.Helper()
	want := []string{"get", "get", "a", "z"}
	if len(m) != len(want) {
		t.Fatalf("expected %d methods, got %+v", len(want), m)
	}
	for i, name := range want {
		if m[i].Name != name {
			t.Fatalf("method %d: got %s, want %s", i, m[i].Name, name)
		}
	}
	checkType(t, m[0].Receiver, box)
	checkType(t, m[0].Signature.Arguments()[0], types.I64)
	checkType(t, m[1].Receiver, label)
	checkType(t, m[1].Signature.Arguments()[0], types.Text)
	checkType(t, m[2].Signature.Parameters()[0].Type, types.I64)
	checkType(t, m[3].Signature.Arguments()[0], types.Bool)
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
		`struct Secret{}; export struct P{}; impl P { leak(self)->Secret{Secret{}} }`,
		`struct Secret{}; export struct P{children:Array<Secret>}`,
		`export struct P{}; impl P { id<T>(self,x:T)->T{x} }`,
		`let a=import("outside.mk"); export struct P{}`,
		`let a=import("schema.mk"); export struct P{}`,
	} {
		info, d := s.Inspect("P")
		if info.Root != nil || len(d) == 0 {
			t.Fatalf("expected rejection: %s %+v", s, d)
		}
		if d[0].Span.Source == nil {
			t.Errorf("unlocated diagnostic: %s %+v", s, d)
		}
	}
}

const record Schema = `export struct Box<T> { value: T }
export struct Item { id: Box<i64>, label: String, active: Bool }`

const handEquality = `fn hand(a:schema.Item,b:schema.Item)->Bool {
    a.id.value == b.id.value && a.label == b.label && a.active == b.active
}
`

// Each call includes session setup, also for the fresh-session benchmarks.
var backends = map[string]func(engine.ModuleOptions, string) engine.Result{
	"interpreter": func(modules engine.ModuleOptions, source string) engine.Result {
		return engine.NewSession(engine.Options{Typed: true, Modules: modules}).Execute("main.mk", source)
	},
	"vm": func(modules engine.ModuleOptions, source string) engine.Result {
		return vmrepl.NewSessionWithModules(vm.Options{}, modules).Execute("main.mk", source)
	},
}

func runBoth(t *testing.T, s Schema, source, want string) {
	t.Helper()
	for name, run := range backends {
		r := run(engine.ModuleOptions{Source: s}, source)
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

func TestEmptyEquality(t *testing.T) {
	const empty Schema = `export struct Empty {}`
	source, d := empty.Equality("Empty")
	if len(d) != 0 {
		t.Fatal(d)
	}
	runBoth(t, empty, source+`derivedEqual(schema.Empty{},schema.Empty{})`, "true")
}

func requireRejection(t *testing.T, source string, d []diagnostic.Diagnostic, reason string) diagnostic.Diagnostic {
	t.Helper()
	if source != "" || len(d) == 0 {
		t.Fatalf("expected %q and no output, got %q %+v", reason, source, d)
	}
	if !strings.Contains(d[0].Message, reason) || d[0].Span.Source == nil {
		t.Fatalf("expected located %q, got %+v", reason, d)
	}
	return d[0]
}

func checkOrigin(t *testing.T, r diagnostic.Diagnostic, frame string, line int) {
	t.Helper()
	if len(r.Stack) != 1 || r.Stack[0].Name != frame {
		t.Fatal(diagnostic.Format(r))
	}
	site := r.Stack[0].Span
	if site.Source == nil || site.Source.Name != "schema.mk" {
		t.Fatal(diagnostic.Format(r))
	}
	if site.Start.Line != line {
		t.Fatalf("want schema line %d: %s", line, diagnostic.Format(r))
	}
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
		{`export struct P{next:Option<P>}`, "P", "unsupported equality field .next"},
		{record, `Item; print(1)`, "public closed"},
		{Schema(wide), "P", "field limit"},
		{Schema(deep), "A9", "path limit"},
		{Schema(deep), "A13", "traversal limit"},
	} {
		source, d := tc.schema.Equality(tc.name)
		requireRejection(t, source, d, tc.reason)
	}
}

func TestGeneratedDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		body, reason, file string
		line               int
	}{
		{"fn broken(x:schema.Item)->Bool { x.missing }", "missing", "test.generated.mk", 2},
		{"fn broken(x:schema.Item)->Bool { x.label }", "Bool", "test.generated.mk", 2},
		{strings.Repeat("true;", maxNodes), "node limit", "test.generated.mk", 1},
		{strings.Repeat(" ", maxBytes), "byte limit", "schema.mk", 2},
	} {
		source, d := record.generate("Item", "test", func(string, Info) (string, []diagnostic.Diagnostic) { return tc.body, nil })
		r := requireRejection(t, source, d, tc.reason)
		if r.Span.Source.Name != tc.file || r.Span.Start.Line != tc.line {
			t.Fatal(diagnostic.Format(r))
		}
		checkOrigin(t, r, "derive test for Item", 2)
	}
}

func benchmarkCheck(schema Schema, source string) func(*testing.B) {
	return func(b *testing.B) {
		for b.Loop() {
			s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: schema})
			if r := s.Analyze("main.mk", source); len(r.Diagnostics) != 0 {
				b.Fatal(r.Diagnostics)
			}
		}
		b.ReportMetric(float64(len(source)), "source-B")
	}
}

func BenchmarkEquality(b *testing.B) {
	b.Run("hand", benchmarkCheck(record, prelude+handEquality))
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
