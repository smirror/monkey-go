package conformance

import (
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"strconv"
	"strings"
	"testing"
)

// These fixed workloads are both correctness fixtures and timing inputs.
// Do not silently change their size, semantics or expected output: a
// changed fixture is a different benchmark and invalidates its baseline.
type performanceWorkload struct {
	name, source, kind, want string
}

func performanceWorkloads() []performanceWorkload {
	return []performanceWorkload{
		{"vm_iterator_128", `range(1000).iter().map(fn(x){x+1}).filter(fn(x){x>10}).take(128).collect().len()`, "INTEGER", "128"},
		{"vm_mixed_update_128", `struct P{x:i64};let mut a=[P{x:0}];for i in range(127){a[0].x+=1};a[0].x+=1`, "INTEGER", "128"},
		{"vm_enum_match_128", `enum E{A,B(i64)};let mut sum=0;for i in range(128){sum+=match E.B(i){E.A=>0,E.B(x)=>x}};sum`, "INTEGER", "8128"},
		{"vm_dynamic_128", `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};let r:dyn Reader=P{x:1};let mut sum=0;for i in range(128){sum+=r.read()};sum`, "INTEGER", "128"},
		{"short", `let x=40; if x>0 {x+2} else {0}`, "INTEGER", "42"},
		{"array_literal_256", "let xs=[" + integerList(256) + "]; xs[255]", "INTEGER", "255"},
		{"divrem_1000", `let mut sum=0;for i in range(1000){sum+=i/7+i%7};sum`, "INTEGER", "73926"},
		{"arithmetic_1000", `let mut sum=0; for i in range(1000) {sum+=i}; sum`, "INTEGER", "499500"},
		{"strings_200", `let mut count=0; for i in range(200) {count+=" alpha,beta,gamma ".trim().split(",").len()}; count`, "INTEGER", "600"},
		{"array_build_scan_256", `let mut xs:Array<i64>=[]; for i in range(256){xs=xs.push(i)}; let mut sum=0; for n in xs{sum+=n}; sum`, "INTEGER", "32640"},
		{"array_u8_build_scan_128", `let mut xs:Array<u8>=[]; for i in range(128){xs=xs.push(u8(i))}; let mut sum=0; for n in xs{sum+=int(n)}; sum`, "INTEGER", "8128"},
		{"array_mixed_scan_200", `let xs=[1,"x",2,"y"]; let mut count=0; for i in range(200){for n in xs{if n=="x"{count+=1}}}; count`, "INTEGER", "200"},
		{"nested_updates_200", `let base=[[1,2],[3,4]]; let mut copy=base; for i in range(200){copy[0,0]=i}; (base[0,0],copy[0,0])`, "TUPLE", "(1, 199)"},
		{"closure_lazy_200", `fn make(n:i64)->fn(i64)->i64{fn(x:i64){n+x}}; let add=make(2); fn choose(lazy x:i64,y:i64){y}; let mut sum=0; for i in range(200){sum+=choose(1/0,add(i))}; sum`, "INTEGER", "20300"},
		{"macro", `macro twice(x){x+x}; let x=20; twice(x)+2`, "INTEGER", "42"},
		{"data_rows_300", `let rows=["alpha,10","beta,20","gamma,30"]; let mut total=0; for i in range(100){for row in rows{let parts=row.split(","); total+=int(parts.get(1).unwrapOr("0"))}}; total`, "INTEGER", "6000"},
	}
}

func integerList(size int) string {
	values := make([]string, size)
	for i := range values {
		values[i] = strconv.Itoa(i)
	}
	return strings.Join(values, ",")
}

func requirePerformanceValue(t testing.TB, value object.Object, kind, want string) {
	t.Helper()
	if value == nil || string(value.Type()) != kind || value.Inspect() != want {
		t.Fatalf("unexpected value: %v, want %s %s", value, kind, want)
	}
}

func requirePerformanceResult(t testing.TB, result engine.Result, kind, want string) {
	t.Helper()
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	requirePerformanceValue(t, result.Value, kind, want)
}

func newPerformanceSession() *engine.Session {
	return engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard})
}

const performanceModuleSource = `const OFFSET=40; fn add(x:i64){x+OFFSET}; {"add":add}`
const performanceModuleCall = `import math as math;math.add(2)`
const performanceREPLSetup = `fn twice(x:i64){x*2}; ()`
const performanceREPLCall = `twice(21)`

type performanceModules struct{ reads int }

func (m *performanceModules) ReadText(name string) (string, fileio.Failure) {
	if name != "math.mk" {
		return "", fileio.NotFound
	}
	m.reads++
	return performanceModuleSource, ""
}

func newPerformanceModuleSession() (*engine.Session, *performanceModules) {
	source := &performanceModules{}
	return engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard, Modules: engine.ModuleOptions{Source: source}}), source
}

func TestPerformanceWorkloadCorrectness(t *testing.T) {
	for _, w := range performanceWorkloads() {
		t.Run(w.name, func(t *testing.T) {
			requirePerformanceResult(t, newPerformanceSession().Execute("bench.mk", w.source), w.kind, w.want)
			// Verify the phase-isolated interpreter path independently.
			checked := checkPerformance(t, expandPerformance(t, parsePerformance(t, w.source)))
			program := lowerPerformance(t, checked)
			requirePerformanceValue(t, evalPerformance(program), w.kind, w.want)
			requirePerformanceValue(t, runPerformanceVM(t, compilePerformance(t, checked)), w.kind, w.want)
		})
	}
}

func TestPerformanceSessionCorrectness(t *testing.T) {
	repl := newPerformanceSession()
	requirePerformanceResult(t, repl.Execute("repl.mk", performanceREPLSetup), "UNIT", "()")
	for range 3 {
		requirePerformanceResult(t, repl.Execute("repl.mk", performanceREPLCall), "INTEGER", "42")
	}
	session, source := newPerformanceModuleSession()
	for range 3 {
		requirePerformanceResult(t, session.Execute("entry.mk", performanceModuleCall), "INTEGER", "42")
	}
	if source.reads != 1 {
		t.Fatalf("cached module read %d times", source.reads)
	}
}
