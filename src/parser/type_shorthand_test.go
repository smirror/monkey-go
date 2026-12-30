package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestCollectionTypeShorthand(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[i64]", "Array<i64>"},
		{"[i64;]", "Matrix<i64>"},
		{"Tensor<i64,1>", "Array<i64>"},
		{"Tensor<i64,2>", "Matrix<i64>"},
		{"Tensor<i64,0>", "Tensor<i64, 0>"},
		{"Tensor<i64,3>", "Tensor<i64, 3>"},
		{"Tensor<i64,64>", "Tensor<i64, 64>"},
		{"Tensor<Tensor<i64,0>,0x3>?", "Option<Tensor<Tensor<i64, 0>, 3>>"},
		{"Tensor<Tensor<i64,1>,1>", "Array<Array<i64>>"},
		{"Tensor<i64,0x2>?", "Option<Matrix<i64>>"},
		{"[[i64;]]", "Array<Matrix<i64>>"},
		{"[[i64];]", "Matrix<Array<i64>>"},
		{"[i64?;]?", "Option<Matrix<Option<i64>>>"},
		{"fn(lazy [i64;])->[i64;]", "fn(lazy Matrix<i64>) -> Matrix<i64>"},
		{"{String: [i64?]}", "HashMap<String, Array<Option<i64>>>"},
		{"[[i64]]", "Array<Array<i64>>"},
		{"(i64, Bool,)", "Tuple<i64, Bool>"},
		{"(i64,)", "Tuple<i64>"},
		{"(i64)", "(i64)"},
		{"()", "()"},
		{"i64??", "Option<Option<i64>>"},
		{"i64? | String", "Option<i64> | String"},
		{"(i64 | String)?", "Option<(i64 | String)>"},
		{"fn(lazy [i64])->i64?", "fn(lazy Array<i64>) -> Option<i64>"},
		{"(fn()->i64)?", "Option<(fn() -> i64)>"},
		{"Box<{String: [i64?]}>", "Box<HashMap<String, Array<Option<i64>>>>"},
		{"lib.Box<(i64, Bool)>?", "Option<lib.Box<Tuple<i64, Bool>>>"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := parseLocatedProgram(t, "let x: "+tc.source+" = 1")
			n := p.Statements[0].(*ast.LetStatement).Name.Annotation
			assertTypeSyntax(t, n, tc.source, tc.want)
			copy := ast.Modify(n, func(n ast.Node) ast.Node { return n }).(*ast.TypeExpression)
			if copy == n || copy.String() != tc.want || copy.Shorthand != n.Shorthand {
				t.Fatal("copy changed shorthand")
			}
			parseLocatedProgram(t, "let x: "+copy.String()+" = 1")
		})
	}
}

func TestMalformedCollectionTypes(t *testing.T) {
	for _, source := range []string{
		"let x: [] = []", "let x: [i64, Bool] = []",
		"let x: Tensor<i64,65> = []", "let x: Tensor<i64,1+2> = []",
		"let x: Tensor<i64,-1> = []", "let x: Tensor<i64,1,2> = []",
		"let x: Tensor<i64,999999999999999999999999> = []",
		"let x: [;] = []", "let x: [i64;2] = []", "let x: [i64;;] = []", "let x: [i64;Bool] = []",
		"let x: {} = {}", "let x: {i64:} = {}",
		"let x: {i64, Bool} = {}", "let x: (?,) = (1,)",
		"let x: (i64,,) = (1,)", "let x: ?i64 = 1",
		"fn() -> {}", "let x: [i64 = []",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatal("accepted " + source)
		}
	}
}

func TestShorthandUsesTypeArguments(t *testing.T) {
	for _, source := range []string{
		"f<[i64]>([])", "f<Tensor<i64,1>>([])", "f<Tensor<i64,2>>([1;])", "f<[i64;]>([1;])", "f<{String:i64}>({})", "f<(i64,Bool)>((1,true))",
		"f<x?>(42)", "f<Container<[i64],Bool>>(x)",
	} {
		p := parseLocatedProgram(t, source)
		call := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		index := call.Function.(*ast.IndexExpression)
		if len(index.TypeArguments) != 1 || index.Index != nil {
			t.Fatal("expected only type arguments: " + source)
		}
	}
	p := parseLocatedProgram(t, "fn(x:i64?)->i64?{some(x?)}")
	fn := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if _, ok := call.Arguments[0].(*ast.PropagateExpression); !ok {
		t.Fatal("value propagation became type syntax")
	}
}

func TestMatrixValueIndexDoesNotBecomeType(t *testing.T) {
	p := parseLocatedProgram(t, "f[[x;y]](42)")
	call := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if len(index.TypeArguments) != 0 {
		t.Fatal("multi-row value literal became a type argument")
	}
	if _, ok := index.Index.(*ast.MatrixLiteral); !ok {
		t.Fatal("lost matrix value subscript")
	}
}

// A qualified user type is not the built-in Tensor family.
func TestQualifiedTensorNameIsNotNormalized(t *testing.T) {
	p := parseLocatedProgram(t, "let x: lib.Tensor<i64, Bool> = 1")
	n := p.Statements[0].(*ast.LetStatement).Name.Annotation
	assertTypeSyntax(t, n, "lib.Tensor<i64, Bool>", "lib.Tensor<i64, Bool>")
}
