package formatter

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"testing"
)

func TestFormatDeferReparses(t *testing.T) {
	source := `fn f(){defer   (fn(){close()})();defer(fn(){close()})();defer (x);
defer/* later */{close()}
defer // capture
out.write<i64>( x );}`
	want := `fn f() { defer (fn() { close() })(); defer(fn() { close() })(); defer(x);
    defer /* later */ { close() }
    defer // capture
    out.write<i64>(x); }`
	for _, input := range []string{source, want} {
		got, reports := Format("test.mk", input)
		if len(reports) != 0 || got != want {
			t.Fatalf("format: %v\n%s", reports, got)
		}
		p := parser.New(lexer.New(got))
		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			t.Fatal(p.Errors())
		}
		body := program.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral).Body
		for i, deferred := range []bool{true, false, false, true, true} {
			if body.Statements[i].(*ast.ExpressionStatement).Deferred != deferred {
				t.Fatalf("wrong defer interpretation at statement %d", i)
			}
		}
	}
}
