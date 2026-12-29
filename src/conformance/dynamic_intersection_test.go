package conformance

import (
	"strings"
	"testing"
)

const dynamicPair = `interface Reader { read(self)->i64 }
interface Writer { write(self, x:i64)->i64 }
struct P { n:i64 }
impl P:Reader {read(self){self.n}}
impl P:Writer {write(self,x){self.n+x}};`

func TestDynamicIntersections(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`let x:dyn (Reader + Writer)=P{n:20};x.write(x.read()+2)`, "42"},
		{`let x:dyn (Writer + Reader)=P{n:20};let y:dyn (Reader + Writer)=x; (x==y, y.read())`, "(true, 20)"},
		{`fn read<T:Reader>(x:T){x.read()};let a:dyn (Reader + Writer)=P{n:42};read(a)`, "42"},
		{`fn use<T:Reader+Writer>(x:T){x.write(x.read())};let a:dyn (Writer+Reader)=P{n:21};use(a)`, "42"},
		{`fn pack<T:Reader+Writer>(v:T)->dyn (Reader+Writer){v};pack(P{n:40}).write(2)`, "42"},
		{`let x:dyn (Reader+Writer)=P{n:40};let f=x.write;f(2)`, "42"},
		{`struct Q{n:i64};impl Q:Reader{read(self){self.n*2}};impl Q:Writer{write(self,x){self.n-x}};let xs:Array<dyn (Reader+Writer)>=[P{n:20},Q{n:22}];xs.map(fn(x){x.write(2)+x.read()})`, "[42, 64]"},
		{`interface Sized{len(self)->i64};interface Rows{iter(self)->Iterator<i64>};impl Array<i64>:Sized{};impl Array<i64>:Rows{};let xs:dyn (Sized+Rows)=[20,22];(xs.len(),xs.iter().collect())`, "(2, [20, 22])"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			source := dynamicPair + tc.expr
			checkValue(t, source, tc.want)
			checkValue(t, formatted(t, "dyn.mk", source), tc.want)
		})
	}
}

func TestDynamicIntersectionErrors(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`interface Other{read(self)->i64};let v:dyn (Reader+Other)=P{n:0}`, "conflicting dynamic method read"},
		{`interface Other{read(self)->String};let v:dyn (Reader+Other)=P{n:0}`, "conflicting dynamic method read"},
		{`struct Q{n:i64};impl Q:Reader{read(self){self.n}};let v:dyn (Reader+Writer)=Q{n:0}`, "does not satisfy interface Writer"},
		{`let v:dyn (Reader+Missing)=P{n:0}`, "unknown interface constraint Missing"},
		{`let v:dyn Reader=P{n:0};let w:dyn (Reader+Writer)=v`, "cannot assign"},
	} {
		got := compareChecked(t, dynamicPair+tc.expr)
		if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, tc.want) {
			t.Errorf("%s: %+v", tc.expr, got)
		}
	}
}

func TestDynamicIntersectionsInModules(t *testing.T) {
	c := Case{Name: "dynamic components", Entry: "main.mk", Modules: map[string]string{
		"lib.mk": dynamicPair + `fn make()->dyn (Writer+Reader){P{n:40}};{"Reader":Reader,"Writer":Writer,"P":P,"make":make}`,
	}}
	run := checkedPair(t, c)
	for _, src := range []string{`let m=import("lib.mk");let x:dyn (m.Reader + m.Writer)=m.make();x.write(2)`, `let y:dyn (m.Writer + m.Reader)=m.P{n:42};y.read()`} {
		got := run(Step{File: "main.mk", Source: src})
		if got.Value == nil || got.Value.Inspect != "42" {
			t.Fatalf("%+v", got)
		}
	}
}
