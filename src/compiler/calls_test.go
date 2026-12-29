package compiler

import (
	"maps"
	"reflect"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
)

func compileCalls(t *testing.T, source string) *bytecode.Program {
	t.Helper()
	p, reports := Compile(engine.AnalyzeTypes("calls.mk", source))
	if len(reports) != 0 {
		t.Fatal(source, reports)
	}
	return p
}

func TestCheckedCallNamesAndArity(t *testing.T) {
	p := compileCalls(t, `interface Adder{add(self,n:i64)->i64};struct P{x:i64};impl P:Adder{add(self,n:i64){self.x+n}}
let p=P{x:40};let d:dyn Adder=p;fn id<T>(x:T)->T{x};
id<i64>(42);
p.add(2);
d.add(2);
(fn(x:i64){x},0)[0](42)`)
	type site struct {
		name  string
		arity uint32
	}
	got := make(map[int]site)
	for pc, name := range p.CallNames {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil || inst.Op != bytecode.CallValue {
			t.Fatalf("%s at %d: %v, %v", name, pc, inst, err)
		}
		got[p.Spans[pc].Start.Line] = site{name, inst.Arg}
	}
	want := map[int]site{3: {"id", 1}, 4: {"add", 2}, 5: {"add", 2}, 6: {"<anonymous>", 1}}
	if !maps.Equal(got, want) {
		t.Fatalf("call sites by line: got %v, want %v", got, want)
	}
}

func TestCheckedParameterLayouts(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   []bool
	}{
		{`fn id(x:i64){x};id(42)`, nil},
		{`fn pick(x:i64,lazy a:i64,lazy b:i64){x};pick(42,1,2)`, []bool{false, true, true}},
		{`fn pick<T>(x:T,lazy a:T,lazy b:T)->T{x};pick<i64>(42,1,2)`, []bool{false, true, true}},
	} {
		p := compileCalls(t, tc.source)
		if got := p.Functions[0].ByName; !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s: got %v, want %v", tc.source, got, tc.want)
		}
	}
}

func TestCallableValuesRequireCheckedTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let f=fn(x:i64){x}`, "monomorphic signature"},
		{`let f:fn(String)->i64=int`, "unsupported compiled builtin"},
	} {
		c := testCompiler(t, tc.source)
		decl := c.checked.Analysis.Program.Statements[0].(*ast.LetStatement)
		delete(c.checked.Analysis.Types, decl.Value)
		c.statement(decl)
		assertLoweringFailure(t, c, tc.want)
	}
}

func TestMethodRequiresCheckedSignature(t *testing.T) {
	c := testCompiler(t, `struct P{x:i64};method P.get(self){self.x};P{x:1}.get()`)
	a := c.checked.Analysis
	n := a.Program.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	call := a.Calls[n]
	call.Signature = nil
	c.methodCall(n, call)
	assertLoweringFailure(t, c, "concrete checked signature")
}
