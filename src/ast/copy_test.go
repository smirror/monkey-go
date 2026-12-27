package ast_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"reflect"
	"strings"
	"testing"
)

func TestModifyCopiesLiteralStorage(t *testing.T) {
	program := parseModifyProgram(t, `[name, 1, 1.25, true, "text", ()]`)
	array := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ArrayLiteral)
	for _, original := range array.Elements {
		copied := ast.Modify(original, func(node ast.Node) ast.Node { return node })
		if copied == original {
			t.Fatalf("rewriting reused a mutable %T", original)
		}
		if !reflect.DeepEqual(copied, original) {
			t.Fatalf("copy lost literal values or source: %#v", copied)
		}
	}
}

func TestModifyInPlaceCallbackDoesNotChangeOriginal(t *testing.T) {
	original := parseModifyProgram(t, "1 + 1")
	rewritten := ast.Modify(original, func(node ast.Node) ast.Node {
		if integer, ok := node.(*ast.IntegerLiteral); ok {
			integer.Value = 2
			integer.Token.Literal = "2"
		}
		return node
	})
	assertNodeString(t, rewritten, "(2 + 2)")
	assertNodeString(t, original, "(1 + 1)")
}

func TestModifyCopiesParameterBindings(t *testing.T) {
	for _, source := range []string{"fn(first, second) { first; }", "macro(first, second) { first; }"} {
		original := parseModifyProgram(t, source)
		before := original.String()
		copied := ast.Modify(original, func(node ast.Node) ast.Node { return node }).(*ast.Program)
		expression := copied.Statements[0].(*ast.ExpressionStatement).Expression
		parameters := bindingParameters(expression)
		parameters[0].Value = "mutated"
		parameters[1] = &ast.Identifier{Value: "replacement"}
		assertNodeString(t, original, before)
	}
}

func TestModifyCopiesDeclarationBindings(t *testing.T) {
	original := parseModifyProgram(t, "let item = 1; for item in [1] { item; }")
	before := original.String()
	copied := ast.Modify(original, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	copied.Statements[0].(*ast.LetStatement).Name.Value = "changed"
	copied.Statements[1].(*ast.ForInStatement).Variable.Value = "changed"
	assertNodeString(t, original, before)
}

func bindingParameters(node ast.Expression) []*ast.Identifier {
	switch node := node.(type) {
	case *ast.FunctionLiteral:
		return node.Parameters
	case *ast.MacroLiteral:
		return node.Parameters
	}
	return nil
}

func TestASTRewritersCopyLoopControl(t *testing.T) {
	rewriters := []struct {
		name string
		copy ast.Modifier
	}{
		{"Modify", func(node ast.Node) ast.Node {
			return ast.Modify(node, func(current ast.Node) ast.Node { return current })
		}},
		{"Rewrite", func(node ast.Node) ast.Node {
			return ast.Rewrite(node, func(current ast.Node) (ast.Node, bool) { return current, true })
		}},
	}
	for _, rewriter := range rewriters {
		t.Run(rewriter.name, func(t *testing.T) {
			checkLoopControlCopies(t, rewriter.copy)
		})
	}
}

func checkLoopControlCopies(t *testing.T, copyTree ast.Modifier) {
	t.Helper()
	for _, keyword := range []string{"break", "continue"} {
		source := "macro() { for i in range(2) { " + keyword + "; } }"
		original := parseMacroDefinition(t, "macros.mk", source)
		control := macroLoopControl(original)
		span := control.Span()
		copied := copyTree(original).(*ast.MacroLiteral)
		clonedControl := macroLoopControl(copied)
		if clonedControl == control {
			t.Fatalf("rewriting reused a mutable %s statement", keyword)
		}
		if !reflect.DeepEqual(original, copied) {
			t.Fatalf("rewriting lost %s syntax or source locations", keyword)
		}
		ast.SetSpan(clonedControl, token.Span{})
		if control.Span() != span {
			t.Fatalf("rewriting shared the %s statement's source location", keyword)
		}
		again := copyTree(original).(*ast.MacroLiteral)
		if macroLoopControl(again).Span() != span {
			t.Fatalf("reusing the definition lost the %s source location", keyword)
		}
	}
}

func macroLoopControl(macro *ast.MacroLiteral) ast.Statement {
	loop := macro.Body.Statements[0].(*ast.ForInStatement)
	return loop.Body.Statements[0]
}

func TestContractOptionMethod(t *testing.T) {
	for source, allowed := range map[string]bool{
		"x.isSome()": true, "r.unwrapOr(0)": true,
		"isSome(x)": false, "f().isSome()": false, "x.unwrapOr()": false, "x.get(0)": false,
	} {
		p := parseModifyProgram(t, source)
		call := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		if (ast.ContractOptionMethod(call) != nil) != allowed {
			t.Errorf("unexpected contract method recognition for %s", source)
		}
	}
}

func TestContractObservations(t *testing.T) {
	for source, allowed := range map[string]bool{
		"xs.len()": true, "x.isSome()": true, "x.unwrapOr(0)": true,
		"xs.len(1)": false, "f()": false, "xs.first()": false, "p.xs.len()": false,
	} {
		p := parseModifyProgram(t, source)
		call := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		if (ast.ContractObservation(call) != nil) != allowed {
			t.Errorf("unexpected observation: %s", source)
		}
	}
}

func TestContractCopy(t *testing.T) {
	program := parseModifyProgram(t, "fn f(x:i64)->i64 requires{x>0} ensures(r){r==x}{x}")
	fn := program.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	copyFn := ast.Modify(fn, func(node ast.Node) ast.Node { return node }).(*ast.FunctionLiteral)
	if !reflect.DeepEqual(copyFn, fn) || !strings.Contains(fn.String(), "ensures(r)") {
		t.Fatal(fn, copyFn)
	}
	if copyFn.Contract.TokenLiteral() != "requires" {
		t.Fatal(copyFn.Contract)
	}
	copyFn.Contract.Requires = nil
	copyFn.Contract.Result.Value = "changed"
	if fn.Contract.Result.Value != "r" || fn.Contract.Requires == nil {
		t.Fatal("shared contract syntax")
	}
	if copyFn.Contract.TokenLiteral() != "ensures" {
		t.Fatal(copyFn.Contract)
	}
}
