package parser

import (
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestExportNamesAndLocations(t *testing.T) {
	const src = `let export=fn(x){x};export(42)
export fn add(x,y){x+y}
export const answer=42
export let plus=add
export struct P{x:i64}
export enum E{A}
export interface Reader{read(self)->i64}
export alias Index=i64
export type Id=i64`
	program := parseLocatedProgram(t, src)
	want := []string{"add", "answer", "plus", "P", "E", "Reader", "Index", "Id"}
	if len(program.Exports) != len(want) {
		t.Fatal(program.Exports)
	}
	for i, name := range program.Exports {
		if name.Literal != want[i] || name.Span.Start.Line != i+2 {
			t.Errorf("export %d: %+v", i, name)
		}
		checkSpanText(t, name.Span, want[i])
	}
}

func TestExportDiagnostics(t *testing.T) {
	for _, tc := range []struct{ src, message string }{
		{`export fn f(){1}; export const f=1`, "duplicate module export f"},
		{`export let x=42;let x=99`, "cannot redeclare exported name x"},
		{`export let x=42;let (x,y)=(1,2)`, "cannot redeclare exported name x"},
		{`export const a=42; {"x":a}`, "not both"},
		{`fn f(){ export let a=42 }`, "top-level declaration"},
		{`export macro m(x){x}`, "named function"},
		{`export let (x,y)=(1,2)`, "named function"},
		{`export fn(x){x}`, "named function"},
		{`export const =42`, "IDENT"},
	} {
		p := New(lexer.New(tc.src))
		p.ParseProgram()
		if len(p.Errors()) == 0 || !strings.Contains(p.Errors()[0], tc.message) {
			t.Errorf("%s: %v", tc.src, p.Errors())
		}
	}
}
