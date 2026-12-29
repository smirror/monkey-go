package conformance

import (
	"strings"
	"testing"
)

func TestExportDeclarations(t *testing.T) {
	const lib = `print("init");let hidden=1;
export const OFFSET=40
export fn add(x,y){x+y}
export fn id<T>(x:T)->T {x}
export struct Box<T>{value:T}
export let plus=add
export fn answer(){plus(OFFSET,hidden+1)}`
	for _, source := range []string{lib, formatted(t, "lib.mk", lib)} {
		c := Case{Name: "export declarations", Entry: "main.mk", Modules: map[string]string{
			"lib.mk":     source,
			"forward.mk": `import lib as m;export let sum=m.plus`,
		}, Steps: []Step{
			{File: "main.mk", Source: `import lib as m;let b:m.Box<i64>=m.Box<i64>{value:m.answer()};(b.value,m.id("hi"),m.id(7),m.add(40,2))`,
				Want: Outcome{Value: &Value{"TUPLE", "(42, hi, 7, 42)"}, Stdout: "init\n"}},
			{File: "next.mk", Source: `import forward as forward;forward.sum(m.OFFSET,2)`, Want: Outcome{Value: &Value{"INTEGER", "42"}}},
			{File: "private.mk", Source: `m.hidden`, Want: Outcome{Diagnostics: []Diagnostic{{Kind: "type", Message: "unknown field hidden on module lib.mk", Location: Location{"private.mk", 1, 3}}}}},
		}}
		runCheckedCase(t, c)
	}
}

func TestExportDeclarationFailures(t *testing.T) {
	for _, tc := range []struct{ module, want string }{
		{`export const a=1; export const a=2`, "duplicate module export a"},
		{`export fn f(){42}; {"f":f}`, "not both"},
		{`fn outer(){export const x=42};{}`, "top-level declaration"},
		{`export macro m(x){x}`, "named function"},
		{`export let (a,b)=(1,2)`, "named function"},
	} {
		c := Case{Name: tc.module, Modules: map[string]string{"lib.mk": tc.module}}
		got := checkedPair(t, c)(Step{File: "main.mk", Source: `import lib as lib;`})
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, tc.want) {
			t.Errorf("%s: %+v", tc.module, got)
		}
	}
}
