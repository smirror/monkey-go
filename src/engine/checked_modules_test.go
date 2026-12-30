package engine

import (
	"bytes"
	"monkey-go/src/diagnostic"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
	"testing"
)

type countingModuleSource struct {
	files memoryModules
	reads map[string]int
}

func (s *countingModuleSource) ReadText(name string) (string, fileio.Failure) {
	s.reads[name]++
	return s.files.ReadText(name)
}

func TestTypedModulesExportValuesAndCallables(t *testing.T) {
	files := memoryModules{
		"lib.mk": `const OFFSET=40
		fn add(x:i64){OFFSET+x}
		fn id<T>(x:T){x}
		{"add":add,"label":"lib","offset":OFFSET,"id":id}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; (lib.add(2),lib.label,lib.offset,lib.id("text"),lib.id(7))`, "(42, lib, 40, text, 7)")
	executeTypedWant(t, s, `let f:fn(i64)->i64=lib.add; f(2)`, "42")
	typedFailureWant(t, s, `lib.add("wrong")`, "cannot assign String to i64")
	typedFailureWant(t, s, `lib.OFFSET`, "unknown field OFFSET")
	typedFailureWant(t, s, `let mut m=lib; m.offset=0`, "module exports are immutable")
	executeTypedWant(t, s, `let mut copy=lib.offset; copy=1; lib.offset`, "40")
}

func TestModuleBoundMethodAndTypeExport(t *testing.T) {
	var out bytes.Buffer
	source := &countingModuleSource{files: memoryModules{
		"nested.mk": `print("once");struct P{x:i64};method P.get(self){self.x};let p=P{x:42};{"P":P,"p":p,"get":p.get}`,
	}, reads: make(map[string]int)}
	s := NewSession(Options{Typed: true, Stdout: &out, Modules: ModuleOptions{Source: source}})
	executeTypedWant(t, s, `import nested as m;let p:m.P=m.p;let read=p.get;(read(),m.get())`, "(42, 42)")
	if source.reads["nested.mk"] != 1 || strings.Count(out.String(), "once") != 1 {
		t.Fatal(source.reads, out.String())
	}
}

func TestTypedModuleGraphAndRuntimeCache(t *testing.T) {
	var out bytes.Buffer
	source := &countingModuleSource{files: memoryModules{
		"shared.mk":    `print("shared"); let mut n=0; fn next(){n+=1}; {"next":next}`,
		"app/left.mk":  `import "../shared.mk" as base; print("left"); {"base":base}`,
		"app/right.mk": `import ".././shared.mk" as base; print("right"); {"base":base}`,
	}, reads: make(map[string]int)}
	s := NewSession(Options{Typed: true, Stdout: &out, Modules: ModuleOptions{Source: source, Entry: "app/main.mk"}})
	executeTypedWant(t, s, `import left as a; import right as b; a.base==b.base`, "true")
	executeTypedWant(t, s, `a.base.next()+b.base.next()`, "3")
	executeTypedWant(t, s, `import "../shared.mk" as shared; shared==a.base`, "true")
	if out.String() != "shared\nleft\nright\n" {
		t.Fatalf("initialization output: %q", out.String())
	}
	for _, name := range []string{"shared.mk", "app/left.mk", "app/right.mk"} {
		if source.reads[name] != 1 {
			t.Fatalf("module %s read %d times", name, source.reads[name])
		}
	}
}

func TestTypedModuleAnalysisDoesNotExecuteAndPinsSource(t *testing.T) {
	var out bytes.Buffer
	source := &countingModuleSource{files: memoryModules{
		"lib.mk": `print("init"); struct P{x:i64}; fn make(){P{x:42}}; {"make":make}`,
	}, reads: make(map[string]int)}
	options := ModuleOptions{Source: source}
	a := NewTypeSessionWithModules(options)
	checked := a.Analyze("main.mk", `import lib as m; m.make().x`)
	if len(checked.Diagnostics) != 0 || !types.Equal(checked.Type, types.I64) {
		t.Fatalf("analysis: %+v", checked.Diagnostics)
	}
	// Checking a declaration in a runtime session does not initialize the module.
	s := NewSession(Options{Typed: true, Stdout: &out, Modules: options})
	executeTypedWant(t, s, `fn load(){import lib as m; m}; ()`, "()")
	if out.Len() != 0 {
		t.Fatal("module initialized before call")
	}
	source.files["lib.mk"] = `print("changed"); {"make":fn(){"bad"}}`
	executeTypedWant(t, s, `let first=load(); import "./lib.mk" as second; first.make().x+second.make().x`, "84")
	if out.String() != "init\n" || source.reads["lib.mk"] != 2 {
		t.Fatalf("snapshot mismatch: %q, reads %v", out.String(), source.reads)
	}
}

func TestTypedModuleFailuresAreTransactional(t *testing.T) {
	var out bytes.Buffer
	files := memoryModules{
		"ok.mk":        `print("ok"); {"n":42}`,
		"bad.mk":       `print("bad"); let n:i64="not an integer"; {"n":n}`,
		"a.mk":         `import b as b; {"b":b}`,
		"b.mk":         `import a as a; {"a":a}`,
		"duplicate.mk": `{"n":1,"n":2}`,
		"dynamic.mk":   `let key="n"; {key:42}`,
		"wrong.mk":     `42`,
		"early.mk":     `return (42,); {"n":42}`,
	}
	s := NewSession(Options{Typed: true, Stdout: &out, Modules: ModuleOptions{Source: files, Entry: "main.mk"}})
	for _, tc := range []struct{ source, want string }{
		{`print("main"); import bad as m; m.n`, "cannot assign"},
		{`import a as a`, "cyclic module import"},
		{`import duplicate as duplicate`, "duplicate typed module export"},
		{`import dynamic as dynamic`, "export names must be string literals"},
		{`import wrong as wrong`, "literal export map"},
		{`import early as early`, "cannot return before"},
		{`import "../outside.mk" as outside`, "invalid module path"},
		{`import main as main`, "cyclic module import"},
		{`import ok as m; let n:i64="bad"`, "cannot assign"},
	} {
		res := s.Execute("main.mk", tc.source)
		if len(res.Diagnostics) == 0 || !strings.Contains(diagnostic.Format(res.Diagnostics[0]), tc.want) {
			t.Fatalf("%s: %+v", tc.source, res.Diagnostics)
		}
	}
	checkDiagnostic(t, s.Execute("main.mk", `let path="ok"; import path + ".mk" as dynamic`), diagnostic.Syntax, "newline or semicolon after import")
	if out.Len() != 0 {
		t.Fatalf("failed check executed user code: %q", out.String())
	}
	// Rejected submissions do not pin new source snapshots.
	files["ok.mk"] = `print("new"); {"n":"text"}`
	executeTypedWant(t, s, `import ok as fresh; fresh.n`, "text")
	if out.String() != "new\n" {
		t.Fatal(out.String())
	}
}

func TestTypedModuleFailureLocationsAndRetry(t *testing.T) {
	files := memoryModules{
		"bad.mk":     `let n:i64="bad"; {"n":n}`,
		"runtime.mk": `let n=1/0; {"n":n}`,
		"wrapper.mk": `import bad as m; {"n":m.n}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	d := checkDiagnostic(t, s.Execute("entry.mk", `import wrapper as wrapper`), typecheck.DiagnosticKind, "cannot assign")
	if d.Span.Source.Name != "bad.mk" || len(d.Stack) != 2 || d.Stack[0].Span.Source.Name != "wrapper.mk" || d.Stack[1].Span.Source.Name != "entry.mk" {
		t.Fatalf("lost dependency diagnostic: %+v", d)
	}
	files["bad.mk"] = `{"n":42}`
	executeTypedWant(t, s, `import wrapper as fixed; fixed.n`, "42")
	d = checkDiagnostic(t, s.Execute("entry.mk", `import runtime as runtime`), diagnostic.Runtime, "division by zero")
	if d.Span.Source.Name != "runtime.mk" {
		t.Fatalf("lost runtime source: %+v", d)
	}
	// A runtime failure does not permit untyped replacement of the pinned plan.
	files["runtime.mk"] = `{"n":"changed"}`
	checkDiagnostic(t, s.Execute("entry.mk", `import runtime as retried`), diagnostic.Runtime, "division by zero")
	executeTypedWant(t, s, "42", "42")
}

func TestTypedModuleEmptyAndIndependentSessions(t *testing.T) {
	files := memoryModules{"empty.mk": "{}", "lib.mk": `struct P{x:i64}; {"p":P{x:42}}`}
	a, b := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}}), NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, a, `import empty as first; import "./empty.mk" as second; first==second`, "true")
	executeTypedWant(t, a, `import lib as m; m.p.x`, "42")
	executeTypedWant(t, b, `import lib as m; m.p.x`, "42")
	at, _ := a.LookupType("m")
	bt, _ := b.LookupType("m")
	if types.Equal(at, bt) {
		t.Fatal("module identities shared across sessions")
	}
}

func TestTypedModulePublicTypes(t *testing.T) {
	files := memoryModules{
		"geometry.mk": `
struct Point { x:i64, y:i64 }
struct Box<T> { value:T }
enum Event { Idle, Move(Point) }
enum Choice<T> { Empty, Value(T) }
struct Private { value:i64 }
type Count i64
type Bytes Array<u8>
fn make(x:i64)->Point { Point{x:x,y:2} }
fn sum(p:Point)->i64 {p.x+p.y}
{"Point":Point,"Box":Box,"Event":Event,"Choice":Choice,"Count":Count,"Bytes":Bytes,"make":make,"sum":sum}
`,
		"same.mk":  `import geometry as geo; type Position geo.Point; {"Position":Position}`,
		"other.mk": `struct Point{x:i64,y:i64}; {"Point":Point}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import geometry as geo; let p:geo.Point=geo.make(40); geo.sum(p)`, "42")
	executeTypedWant(t, s, `let p2=geo.Point{x:20,y:22}; geo.sum(p2)`, "42")
	executeTypedWant(t, s, `let box:geo.Box<u8>=geo.Box{value:42}; let b:geo.Box<u8>=box; type(b.value)`, "U8")
	executeTypedWant(t, s, `fn readBox<T>(x:geo.Box<T>){x.value}; readBox(geo.Box{value:"hello"})`, "hello")
	executeTypedWant(t, s, `fn identity<T>(x:T){x}; identity<geo.Point>(p).x`, "40")
	executeTypedWant(t, s, `let count:geo.Count=42; let bytes:geo.Bytes=geo.Bytes([42]); i64(count)`, "42")
	executeTypedWant(t, s, `let event:geo.Event=geo.Event.Move(p); match event{geo.Event.Idle=>0,geo.Event.Move(v)=>geo.sum(v)}`, "42")
	executeTypedWant(t, s, `let e=geo.Event.Move(p); match e{geo.Event.Idle=>0,geo.Event.Move(v)=>v.x+v.y}`, "42")
	executeTypedWant(t, s, `let c:geo.Choice<u8>=geo.Choice.Value(42); match c{geo.Choice<u8>.Empty=>0,geo.Choice<u8>.Value(v)=>i64(v)}`, "42")
	executeTypedWant(t, s, `let c=geo.Choice<u8>.Value(42); match c{geo.Choice<u8>.Empty=>0,geo.Choice<u8>.Value(v)=>i64(v)}`, "42")
	executeTypedWant(t, s, `import same as same; let q:same.Position=same.Position(p); geo.sum(underlying(q))`, "42")
	executeTypedWant(t, s, `import "./geometry.mk" as again; let q:again.Point=p; geo.sum(q)`, "42")
	executeTypedWant(t, s, `let alias=geo; let q:alias.Point=p; geo.sum(q)`, "42")
	// A type-only qualifier inside an annotation does not read the
	// module value or capture it as a runtime argument.
	executeTypedWant(t, s, `fn field(p:geo.Point){p.x}; field(p)`, "40")
	executeTypedWant(t, s, `method geo.Point.sum(self){self.x+self.y}; p.sum()`, "42")
	typedFailureWant(t, s, `import other as other; let wrong:other.Point=p`, "cannot assign")
	typedFailureWant(t, s, `let wrong:geo.Private=geo.Private{value:1}`, "no exported type Private")
	typedFailureWant(t, s, `geo.Point`, "unknown field Point")
	typedFailureWant(t, s, `let wrong:geo.Box<i64>=box`, "cannot assign")
	typedFailureWant(t, s, `let mut changing=geo; let wrong:changing.Point=p`, "immutable eager module binding")
	typedFailureWant(t, s, `fn f(){let geo=1; let wrong:geo.Point=p}; ()`, "not a module namespace")
	executeTypedWant(t, s, `geo.sum(p)`, "42")
}

func TestTypedModuleTypeOnlyExportsAndAmbiguity(t *testing.T) {
	files := memoryModules{
		"only.mk":     `struct P{x:i64}; {"P":P}`,
		"mixed.mk":    `struct P{x:i64}; let P=1; {"P":P}`,
		"contract.mk": `interface Reader{read(self)->i64}; {"Reader":Reader}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import only as m; let p:m.P=m.P{x:42}; p.x`, "42")
	typedFailureWant(t, s, `m.P`, "unknown field")
	executeTypedWant(t, s, `import contract as contracts; struct R{value:i64}; impl R: contracts.Reader {read(self){self.value}}; fn read<T:contracts.Reader>(r:T){r.read()}; read(R{value:42})`, "42")
	typedFailureWant(t, s, `let x:contracts.Reader=R{value:42}`, "only a generic constraint")
	typedFailureWant(t, s, `contracts.Reader`, "unknown field")
	for _, tc := range []struct{ source, want string }{
		{`import mixed as mixed`, "ambiguous module export"},
	} {
		res := s.Execute("typed.mk", tc.source)
		if len(res.Diagnostics) == 0 || !strings.Contains(res.Diagnostics[0].Message, tc.want) {
			t.Fatalf("%s: %+v", tc.source, res.Diagnostics)
		}
	}
}
