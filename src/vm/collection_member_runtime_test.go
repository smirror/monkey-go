package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"testing"
)

func TestCollectionRuntimePipelines(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`Iterator.unfold(1,fn(lazy n:i64){some((n,n+1))}).take(2).collect()`, "[1, 2]"},
		{`[1,0,2].iter().flatMap(fn(lazy n:i64){range(n).iter()}).enumerate().zip("雪🌱".iter()).collect()`, "[((0, 0), 雪), ((1, 0), 🌱)]"},
		{`"雪🌱".iter().collect()`, "[雪, 🌱]"},
		{`range(1000000).iter().filter(fn(x){x>10}).take(3).collect()`, "[11, 12, 13]"},
		{`let mut n=0;let it=[1,2].iter().map(fn(x){n+=1;x});let a=it.collect();let b=it.collect();(a,b,n)`, "([1, 2], [1, 2], 4)"},
		{`[1,2,3].map(fn(x){x*2}).filter(fn(x){x>2})`, "[4, 6]"},
		{`[1,2].iter().map(fn(lazy x:i64)->i64{x+x}).collect()`, "[2, 4]"},
		{`[1,2].iter().map(fn(x){[x].iter().map(fn(y){y+1}).collect()[0]}).collect()`, "[2, 3]"},
		{`let mut n=0;for x in [1,2,3].iter().map(fn(x){n+=1;x}){break};n`, "1"},
		{`let mut total=0;for (k,v) in {2:20,1:22}.entries(){total+=v};total`, "42"},
		{`(42,true).len()`, "2"},
		{`let t:Tensor<i64>=[1,2;3,4];Tensor.narrow<Matrix<i64>>(t)`, "Some([1, 2; 3, 4])"},
		{`Tensor.zeros<i64>([1,2,3]).map(fn(x){x+1}).sum(2)`, "[3, 3;]"},
		{`[1,2;3,4].transpose([1,0]).get(0,1)`, "Some(3)"},
		{`let mut t=Tensor.zeros<i64>([1,1,2]);t[0,0,1]=42;(t[0,0,-1],t[4,1/0,1])`, "(42, None)"},
		{`let mut a=[[1,2;3,4]];a[0,1,1]+=38;a[0,1,1]`, "42"},
		{`let a={"x":[[1],[2]]};(a["x",1,0],a["y",1/0,0])`, "(2, None)"},
		{`let t:Tensor<i64>=[1,2];t[1/0,1/0]`, "None"},
		{`[1].iter().map(fn(x){1/0}).take(0).collect()`, "[]"},
		{`[3,1,2].sort().reverse()[1:]`, "[2, 1]"},
		{`" 日本🙂 ".trim()[-2:]`, "本🙂"},
		{`ok(21).andThen(fn(x){ok(x*2)})`, "Ok(42)"},
		{`err("oops").orElse(fn(e){ok(e.len())})`, "Ok(4)"},
		{`fn f(o:Option<i64>)->Option<i64>{some(o?+1)};(f(none()),f(some(41)))`, "(None, Some(42))"},
		{`fn f()->Result<i64,String>{ok(err("bad")?)};f()`, "Err(bad)"},
		{`fn id<T>(x:T)->T{x};let f:fn(i64)->i64=id;f`, "fn(x){\nx\n}"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("iterator.mk", tc.source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := Run(p)
			if len(got.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics)
			}
			if got.Value.Inspect() != tc.want {
				t.Fatal(got.Value, tc.want)
			}
		})
	}
}

func TestCollectionMemberReleasesOperands(t *testing.T) {
	caller := &object.Integer{Value: 7}
	for _, name := range []string{"split", "contains"} {
		operand, _, ok := bytecode.CollectionMemberOperand(name)
		if !ok {
			t.Fatal(name)
		}
		backing := []object.Object{caller, &object.String{Value: "a,b"}, &object.String{Value: ","}}
		m := machine{stack: backing}
		if err := m.collectionMember(operand); err != nil {
			t.Fatal(err)
		}
		if len(m.stack) != 2 || m.stack[0] != caller {
			t.Fatalf("%s: damaged caller stack", name)
		}
		if backing[2] != nil {
			t.Fatalf("%s: retained argument beyond result", name)
		}
	}
}

func TestCollectionRuntimeInvalidOperands(t *testing.T) {
	p := programForTest(t, bytecode.Instruction{Op: bytecode.CollectionMember, Arg: 99}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "unknown collection member")
	p = programForTest(t, bytecode.Instruction{Op: bytecode.CollectionMember}, bytecode.Instruction{Op: bytecode.Halt})
	assertVMFailure(t, p, "stack underflow")
	m := machine{}
	if m.collectionMember(99) == nil {
		t.Fatal("invalid member accepted")
	}
	if _, ok := m.collectionResult("missing", nil).(*object.Error); !ok {
		t.Fatal("invalid lookup accepted")
	}
}

func TestCallbackResolverRejectsInvalid(t *testing.T) {
	m := machine{program: &bytecode.Program{Functions: []bytecode.Function{{Arity: 2}}}}
	for _, value := range []object.Object{&object.Integer{Value: 1}, &compiledClosure{index: 1}, &compiledClosure{template: 1}, &compiledClosure{index: 0}} {
		if _, err := m.resolveCallback(value, 1); err == nil {
			t.Fatal("invalid callback accepted")
		}
	}
}

func TestCallbackBuiltin(t *testing.T) {
	m := machine{}
	fn := &object.Builtin{Fn: func(args ...object.Object) object.Object { return args[0] }}
	call, err := m.resolveCallback(fn, 1)
	if err != nil {
		t.Fatal(err)
	}
	value := &object.Integer{Value: 42}
	if call(value) != value {
		t.Fatal("builtin callback value lost")
	}
}

func TestCallbackRuntimeError(t *testing.T) {
	p, reports := compiler.Compile(engine.AnalyzeTypes("iterator.mk", `[1].iter().map(fn(x){x/0}).collect()`))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	assertVMFailure(t, p, "division by zero")
}
func TestMalformedSliceAndPropagation(t *testing.T) {
	if _, ok := sliceValue([]object.Object{&object.Array{}, &object.String{}, &object.Integer{}}).(*object.Error); !ok {
		t.Fatal("bad slice bound accepted")
	}
	m := machine{}
	if m.propagate() == nil {
		t.Fatal("no function")
	}
	m.calls = []callFrame{{}}
	if m.propagate() == nil {
		t.Fatal("no operand")
	}
	m.stack = []object.Object{&object.Integer{}}
	if m.propagate() == nil {
		t.Fatal("non-tagged operand")
	}
}
