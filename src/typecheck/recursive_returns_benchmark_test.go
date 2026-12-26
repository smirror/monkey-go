package typecheck_test

import (
	"fmt"
	"strings"
	"testing"

	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"monkey-go/src/typecheck"
)

func returnRing(size int, cycle bool) string {
	var source strings.Builder
	for i := range size {
		body := "n"
		if cycle {
			body = fmt.Sprintf("step%d(n-1)", (i+1)%size)
			if i == 0 {
				body = "if n==0{0}else{" + body + "}"
			}
		}
		fmt.Fprintf(&source, "fn step%d(n:i64){%s};", i, body)
	}
	return source.String() + "step0(64)"
}

// Parse once, then include name resolution and a fresh checker in each sample.
func BenchmarkRecursiveReturns(b *testing.B) {
	for _, tc := range []struct {
		name   string
		source string
	}{
		{"independent64", returnRing(64, false)},
		{"ring64", returnRing(64, true)},
		{"mixedTuple", `fn a(n:i64){(if n==0{1}else{b(n);true},0)};fn b(n:i64){b(n);a(n)};a(0)[0]+1`},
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
