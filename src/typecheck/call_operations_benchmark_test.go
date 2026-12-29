package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"monkey-go/src/typecheck"
)

// Reuse the parsed tree, not the resolution or checked state.
func BenchmarkCallAnalysis(b *testing.B) {
	const declarations = `struct P{x:i64};method P.id<T>(self,x:T)->T{x};let p=P{x:0};`
	for _, tc := range []struct{ name, source string }{
		{"noCalls", `let n=41;n+1`},
		{"methods64", declarations + strings.Repeat(`p.id(1);p.id<i64>(2);`, 32)},
		{"lazyField", declarations + `struct Q{id:fn(lazy i64)->i64};let q=Q{id:fn(lazy n:i64){n+n}};q.id(p.id(21))`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := parser.New(lexer.New(tc.source))
			program := p.ParseProgram()
			if len(p.Diagnostics()) != 0 {
				b.Fatal(p.Diagnostics())
			}
			var result *typecheck.Result
			b.ReportAllocs()
			for b.Loop() {
				result = typecheck.Check(program, nil)
			}
			if result.Next == nil || typecheck.Display(result.Type) != "i64" {
				b.Fatal(result.Diagnostics)
			}
		})
	}
}
