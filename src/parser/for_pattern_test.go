package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestForProductPatterns(t *testing.T) {
	for _, source := range []string{
		"for (key,(a,_)) in items { a }",
		"outer: for mut lib.Box<i64>{value:x} in boxes { x+=1; break outer; }",
		"for (x,) in xs { x }",
	} {
		program := parseForTest(t, source)
		loop := program.Statements[0].(*ast.ForInStatement)
		if loop.Pattern == nil || loop.Variable != nil || !loop.Pattern.IsDestructure() {
			t.Fatal(loop)
		}
		if loop.PatternMutable != strings.Contains(source, "for mut ") {
			t.Fatal("mutability lost")
		}
		copied := ast.Modify(loop, func(n ast.Node) ast.Node { return n }).(*ast.ForInStatement)
		if copied.Pattern == loop.Pattern || copied.String() != loop.String() {
			t.Fatal("pattern not copied or rendered")
		}
		parseForTest(t, loop.String())
	}
}

func TestForProductPatternRejections(t *testing.T) {
	for _, source := range []string{
		"for (a,a) in xs { a }",
		"for (a,1) in xs { a }",
		"for (Some(a),b) in xs { b }",
		"for P{x:1} in xs {}",
		"for P{x:a,y:a} in xs {}",
		"for Some(x) in xs {}",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %s", source)
		}
	}
}
