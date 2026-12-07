package conformance

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"strings"
	"testing"
)

func interpreter(options engine.Options) Session {
	return engine.NewSession(options)
}

func TestInterpreterConformance(t *testing.T) {
	cases, err := Cases()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no fixtures")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if err := c.Run(interpreter); err != nil {
				t.Fatal(err)
			}
		})
	}
}

type fixedSession struct {
	result engine.Result
}

func (s fixedSession) Execute(string, string) engine.Result { return s.result }

func TestSuiteDetectsMismatches(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Outcome
	}{
		{"type", Outcome{Value: &Value{Type: "STRING", Inspect: "42"}}},
		{"value", Outcome{Value: &Value{Type: "INTEGER", Inspect: "43"}}},
		{"stdout", Outcome{Value: &Value{Type: "INTEGER", Inspect: "42"}, Stdout: "extra\n"}},
		{"diagnostic", Outcome{Diagnostics: []Diagnostic{{Kind: "runtime", Message: "failure"}}}},
		{"missing-value", Outcome{}},
	} {
		c := Case{Name: tc.name, Steps: []Step{{File: "test.mk", Source: "42", Want: tc.want}}}
		err := c.Run(func(engine.Options) Session {
			return fixedSession{result: engine.Result{Value: &object.Integer{Value: 42}}}
		})
		if err == nil {
			t.Fatalf("mismatch %s was ignored", tc.name)
		}
		if !strings.Contains(err.Error(), tc.name+" step 1") {
			t.Fatalf("missing case identity: %v", err)
		}
	}
}

func TestDiagnosticWithoutSource(t *testing.T) {
	c := Case{Name: "host", Steps: []Step{{Want: Outcome{Diagnostics: []Diagnostic{{Kind: "io", Message: "failed"}}}}}}
	if err := c.Run(func(engine.Options) Session {
		return fixedSession{result: engine.Result{Diagnostics: []diagnostic.Diagnostic{{Kind: diagnostic.IO, Message: "failed"}}}}
	}); err != nil {
		t.Fatal(err)
	}
}

func TestTypedRecordUpdateConformance(t *testing.T) {
	for _, tc := range []struct{ name, source, kind, inspect string }{
		{"record-alias", "struct P{x:i64}; let a=new P{x:1}; let mut b=a; b.x+=41; (a,b)", "TUPLE", "(P {x: 1}, P {x: 42})"},
		{"mixed-path", "struct P{x:i64}; struct B{m:Matrix[P]}; let a=new B{m:[new P{x:1};]}; let mut b=a; b.m[0,0].x=42; (a.m[0,0], b.m[0,0])", "TUPLE", "(P {x: 1}, P {x: 42})"},
		{"explicit-ref", "struct P{r:Ref[i64]}; let a=new P{r:ref(1)}; let mut b=a; b.r.write(42); a.r.read()", "INTEGER", "42"},
	} {
		t.Run(tc.name,func(t *testing.T){
			c := Case{Name:tc.name, Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err := c.Run(func(options engine.Options) Session { options.Typed=true; return interpreter(options) }); err!=nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTypedConstantConformance(t *testing.T) {
	for _, tc:=range []struct{ name,source,kind,inspect string }{
		{"constant-fold", "const a=6*7; const b=a+1; b", "INTEGER","43"},
		{"constant-array-update", "const a=[1,2]; let mut b=a; b[0]=42; (a,b)", "TUPLE","([1, 2], [42, 2])"},
		{"constant-short-circuit", "const n=if (true){42}else{1/0}; n", "INTEGER","42"},
	} {
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}

func TestTypedEnumConformance(t *testing.T) {
	for _,tc:=range []struct{name,source,kind,inspect string}{
		{"enum-nullary","enum Status{Idle,Running(i64)}; Status.Idle","ENUM","Status.Idle"},
		{"enum-payload","enum E{A,B(i64,i64)}; match E.B(20,22){E.A=>0,E.B(x,y)=>x+y}","INTEGER","42"},
		{"enum-nominal","enum E{A}; enum F{A}; E.A==F.A","BOOLEAN","false"},
		{"enum-nested","enum E{A,B(i64)}; match some(E.B(42)){None=>0,Some(E.A)=>0,Some(E.B(x))=>x}","INTEGER","42"},
	}{
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}

func TestTypedUserMethodConformance(t *testing.T) {
	for _,tc:=range []struct{name,source,kind,inspect string}{
		{"method-value","struct P{x:i64}; fn P.shift(mut self,n:i64)->P{self.x+=n;self}; let a=new P{x:1}; (a,a.shift(41))","TUPLE","(P {x: 1}, P {x: 42})"},
		{"enum-method","enum E{A,B(i64)}; fn E.value(self){match self{E.A=>0,E.B(n)=>n}}; E.B(42).value()","INTEGER","42"},
	}{
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}

func TestFixedNumericConformance(t *testing.T) {
	for _,tc:=range []struct{name,source,kind,inspect string}{
		{"i32-arithmetic","let a:i32=20; a+22","I32","42"},
		{"u8-constant","const a:u8=41; const b=a+1; b","U8","42"},
		{"f32-rounding","let n:f32=16777216; (n+1)-n","F32","0.0"},
		{"u32-exact-comparison","let n:u32=4294967295; n==4294967295.0","BOOLEAN","true"},
	}{
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}

func TestAllIntegerWidthsConformance(t *testing.T) {
	for _,tc:=range []struct{name,source,kind,inspect string}{
		{"i8-arithmetic","let x:i8=41; x+1","I8","42"},
		{"i16-arithmetic","let x:i16=-32768; x+1","I16","-32767"},
		{"u16-arithmetic","let x:u16=65535; x-1","U16","65534"},
		{"u64-max","let x:u64=18446744073709551615; x","U64","18446744073709551615"},
		{"i128-min","let x:i128=-170141183460469231731687303715884105728; x","I128","-170141183460469231731687303715884105728"},
		{"u128-constant","const x:u128=18446744073709551616; const y=x+1; y","U128","18446744073709551617"},
	}{
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}

func TestInterfaceConstraintConformance(t *testing.T) {
	for _,tc:=range []struct{name,source,kind,inspect string}{
		{"struct-constraint","interface Reader{method read()->i64}; let f=fn[T:Reader](x:T)->i64{x.read()}; struct P{x:i64}; impl P: Reader {method read(self){self.x}}; f(new P{x:42})","INTEGER","42"},
		{"enum-constraint","interface Reader{method read()->i64}; enum E{Value(i64)}; impl E: Reader {method read(self){match self{E.Value(n)=>n}}}; let f=fn[T:Reader](x:T)->i64{x.read()}; f[E](E.Value(42))","INTEGER","42"},
	}{
		t.Run(tc.name,func(t *testing.T){
			c:=Case{Name:tc.name,Steps:[]Step{{File:"case.mk",Source:tc.source,Want:Outcome{Value:&Value{Type:tc.kind,Inspect:tc.inspect}}}}}
			if err:=c.Run(func(options engine.Options)Session{options.Typed=true;return interpreter(options)});err!=nil{t.Fatal(err)}
		})
	}
}
