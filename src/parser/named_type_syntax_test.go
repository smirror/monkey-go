package parser

import (
	"strings"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/lexer"
)

func TestNamedTypeSyntax(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Array<Matrix<i64>>", "Array<Matrix<i64>>"},
		{"Matrix<Array<i64>>", "Matrix<Array<i64>>"},
		{"Tensor<i64,1>", "Array<i64>"},
		{"Tensor<i64,2>", "Matrix<i64>"},
		{"Tensor<i64,0>", "Tensor<i64, 0>"},
		{"Tensor<i64,3>", "Tensor<i64, 3>"},
		{"Tensor<i64,64>", "Tensor<i64, 64>"},
		{"Option<Tensor<Tensor<i64,0>,0x3>>", "Option<Tensor<Tensor<i64, 0>, 3>>"},
		{"Tensor<Tensor<i64,1>,1>", "Array<Array<i64>>"},
		{"Option<Tensor<i64,0x2>>", "Option<Matrix<i64>>"},
		{"lib.Tensor<i64,Bool>", "lib.Tensor<i64, Bool>"},
		{"Tuple<i64,Bool,>", "Tuple<i64, Bool>"},
		{"Tuple<i64>", "Tuple<i64>"},
		{"(i64)", "(i64)"},
		{"Unit", "Unit"},
		{"Option<Option<i64>>", "Option<Option<i64>>"},
		{"Option<i64> | String", "Option<i64> | String"},
		{"Option<i64 | String>", "Option<i64 | String>"},
		{"fn(lazy Array<i64>)->Option<i64>", "fn(lazy Array<i64>) -> Option<i64>"},
		{"Option<fn()->i64>", "Option<fn() -> i64>"},
		{"Box<HashMap<String,Array<Option<i64>>>>", "Box<HashMap<String, Array<Option<i64>>>>"},
		{"Option<lib.Box<Tuple<i64,Bool>>>", "Option<lib.Box<Tuple<i64, Bool>>>"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := parseLocatedProgram(t, "let x: "+tc.source+" = 1")
			n := p.Statements[0].(*ast.LetStatement).Name.Annotation
			assertTypeSyntax(t, n, tc.source, tc.want)
			copy := ast.Modify(n, func(n ast.Node) ast.Node { return n }).(*ast.TypeExpression)
			if copy == n || copy.String() != tc.want {
				t.Fatal("copy changed named type")
			}
			parseLocatedProgram(t, "let x: "+copy.String()+" = 1")
		})
	}
}

func TestRemovedTypeSyntax(t *testing.T) {
	for _, tc := range []struct{ source, hint string }{
		{"let x: [i64] = []", "Array<T>"},
		{"let x: [i64;] = [1;]", "Matrix<T>"},
		{"let x: {String:i64} = {}", "HashMap<K, V>"},
		{"let x: (i64,) = (1,)", "Tuple<"},
		{"let x: (i64,Bool) = (1,true)", "Tuple<"},
		{"let x: i64? = none()", "Option<T>"},
		{"let x: i64?? = none()", "Option<T>"},
		{"let x: () = ()", "Unit"},
		{"type Names Array<String?>", "Option<T>"},
		{"struct Row { cells: [i64] }", "Array<T>"},
		{"fn f(x: fn()->()) { x() }", "Unit"},
		{"fn f()->(i64, Bool) { (1,true) }", "Tuple<"},
	} {
		p := New(lexer.New(tc.source))
		p.ParseProgram()
		if d := p.Diagnostics(); len(d) == 0 || !strings.Contains(d[0].Message, tc.hint) {
			t.Errorf("%s: expected %q; got %v", tc.source, tc.hint, d)
		}
	}
}

func TestMalformedCollectionTypes(t *testing.T) {
	for _, source := range []string{
		"let x: [] = []", "let x: [3] = []", "let x: [i64, Bool] = []",
		"let x: Tensor<i64,65> = []", "let x: Tensor<i64,1+2> = []",
		"let x: Tensor<i64,-1> = []", "let x: Tensor<i64,1,2> = []",
		"let x: Tensor<i64,999999999999999999999999> = []",
		"let x: [;] = []", "let x: [i64;2] = []", "let x: [i64;;] = []", "let x: [i64;Bool] = []",
		"let x: {} = {}", "let x: {i64:} = {}",
		"let x: {i64, Bool} = {}", "let x: (?,) = (1,)",
		"let x: (i64,,) = (1,)", "let x: ?i64 = 1",
		"fn() -> {}", "let x: [i64 = []", "impl [i64]: Sized {}", "impl {String:i64}: Sized {}",
		"let x: (Array<i64> = []", "let x: fn<i64>Array<i64> = 1",
		"let x: fn(lazy [i64])->Unit = 1", "impl<T,T> Box<T>: Sized {}",
		"impl Array<i64?>: Sized {}", "impl Array<i64>: lib. {}",
		"impl Matrix<i64>: Sized { size(self) -> () {} }",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatal("accepted " + source)
		}
	}
}

func TestNamedTypeArgumentsAndValueExpressions(t *testing.T) {
	for _, source := range []string{
		"f<Array<i64>>([])", "f<Tensor<i64,1>>([])", "f<Tensor<i64,2>>([1;])",
		"f<Matrix<i64>>([1;])", "f<HashMap<String,i64>>({})", "f<Tuple<i64,Bool>>((1,true))",
		"f<Option<i64>>(none())", "f<Container<Array<i64>,Bool>>(x)", "f<Unit>(())",
	} {
		p := parseLocatedProgram(t, source)
		call := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
		index := call.Function.(*ast.IndexExpression)
		if len(index.TypeArguments) != 1 || index.Index != nil {
			t.Fatal("expected only type arguments: " + source)
		}
	}
	p := parseLocatedProgram(t, "fn(x:Option<i64>)->Option<i64>{some(x?)}")
	fn := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if _, ok := call.Arguments[0].(*ast.PropagateExpression); !ok {
		t.Fatal("lost value propagation")
	}
	parseLocatedProgram(t, "type Name String\n?todo")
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
