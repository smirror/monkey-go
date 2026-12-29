package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestImportLocations(t *testing.T) {
	program := parseLocatedProgram(t, `from std.math import sqrt as root;
import app.utils`)
	decl := program.Statements[0].(*ast.LetStatement)
	checkSpanText(t, decl.Span(), "from std.math import sqrt as root;")
	checkSpanText(t, decl.Name.Span(), "root")
	field := decl.Value.(*ast.FieldExpression)
	checkSpanText(t, field.Name.Span, "sqrt")
	call := field.Left.(*ast.CallExpression)
	checkSpanText(t, call.Arguments[0].Span(), "std.math")
	if path := call.Arguments[0].(*ast.StringLiteral).Value; path != "std:math" {
		t.Fatal(path)
	}
	local := program.Statements[1].(*ast.LetStatement)
	checkSpanText(t, local.Name.Span(), "utils")
	if path := local.Value.(*ast.CallExpression).Arguments[0].(*ast.StringLiteral).Value; path != "app/utils.mk" {
		t.Fatal(path)
	}
}

func TestImportWordsRemainIdentifiers(t *testing.T) {
	parseLocatedProgram(t, `let from = fn(as) { as }; from(42);
		let import = from; import(1); obj.from; obj.import; obj.as`)
}

func TestInvalidImportStatements(t *testing.T) {
	for _, input := range []string{
		`import "lib.mk"`, `import "lib.mk" as`, `from "lib.mk" import`,
		"import std.", "import utils as", "import a as x as y", "import a, b",
		"from utils", "from utils import", "from utils import *", "from utils import a, b",
		"from utils import n as", "from utils import f()",
	} {
		p := New(lexer.New(input))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Errorf("accepted %q", input)
		}
	}
}
