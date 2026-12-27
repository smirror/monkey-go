package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestDynamicIntersectionSyntax(t *testing.T) {
	const source = `let x: dyn (lib.Reader + Writer + api.Closer) = value`
	p := parseLocatedProgram(t, source)
	node := p.Statements[0].(*ast.LetStatement).Name.Annotation
	checkSpanText(t, node.Span(), "dyn (lib.Reader + Writer + api.Closer)")
	if node.String() != "dyn (lib.Reader + Writer + api.Closer)" {
		t.Fatal(node)
	}
	copy := ast.Modify(node, func(n ast.Node) ast.Node { return n }).(*ast.TypeExpression)
	if copy.Constraint.Arguments[1] == node.Constraint.Arguments[1] {
		t.Fatal("shared dynamic bound")
	}
	parseLocatedProgram(t, `let dyn=fn(x){x};dyn(42);let y:dyn Reader=v`)
}

func TestInvalidDynamicIntersections(t *testing.T) {
	for _, src := range []string{`let v:dyn ()=x`, `let v:dyn (A+)=x`, `let v:dyn (A+B=x`, `let v:dyn A+B=x`, `let v:dyn (A|B)=x`, `let v:dyn (m.+B)=x`, `impl P:A+B{}`, `macro f($name:ident){$name}`} {
		p := New(lexer.New(src))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Errorf("accepted %s", src)
		}
	}
}
