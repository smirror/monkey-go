package typecheck_test

import (
	"strings"
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"monkey-go/src/typecheck"
)

func TestNamedCollectionTypeIdentity(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let u:(Unit)=(); u`, "Unit"},
		{`let xs:(Array<(i64)>)=[42]; xs`, "Array<i64>"},
		{`let f:(fn()->Unit)=fn(){()}; f()`, "Unit"},
		{`let a:Array<i64>=[42]; let b:Tensor<i64,1>=a; b`, "Array<i64>"},
		{`let a:Tensor<i64,1>=[42]; let b:Array<i64>=a; b`, "Array<i64>"},
		{`let a:Tensor<i64,2>=[1;2]; let b:Matrix<i64>=a; b`, "Matrix<i64>"},
		{`let a:Tensor<i64,2>=[1;2]; a`, "Matrix<i64>"},
		{`fn id<T>(x:Tensor<T,1>)->Tensor<T,1>{x}; id([42])`, "Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<Tensor<i64,2>>([1;2])`, "Matrix<i64>"},
		{`let a:Matrix<i64>=[1,2;3,4]; let b:Tensor<i64,2>=a; b`, "Matrix<i64>"},
		{`fn id<T>(x:T)->T{x}; id<Matrix<i64>>([1;2])`, "Matrix<i64>"},
		{`let a:Matrix<i64>=[1;2]; a`, "Matrix<i64>"},
		{`let a:Array<Matrix<i64>>=[[1;2]]; a`, "Array<Matrix<i64>>"},
		{`let a:Option<Matrix<i64>>=some([1;2]); a`, "Option<Matrix<i64>>"},
		{`let a:HashMap<String,Array<Option<i64>>>={"a":[some(42)]}; a`, "HashMap<String,Array<Option<i64>>>"},
		{`let a:Tuple<i64,Bool>=(42,true); a`, "Tuple<i64,Bool>"},
		{`let a:Tuple<i64>=(42,); a`, "Tuple<i64>"},
		{`let a:Option<Option<i64>>=some(some(42)); a`, "Option<Option<i64>>"},
		{`fn id<T>(x:T)->T{x}; id<Array<i64>>([42])`, "Array<i64>"},
		{`fn id<T>(x:T)->T{x}; id<HashMap<String,i64>>({"a":42})`, "HashMap<String,i64>"},
		{`fn id<T>(x:T)->T{x}; id<Tuple<i64,Bool>>((42,true))`, "Tuple<i64,Bool>"},
		{`fn id<T>(x:T)->T{x}; id<Option<i64>>(some(42))`, "Option<i64>"},
		{`let f:fn(lazy Array<i64>)->Option<i64>=fn(lazy x:Array<i64>)->Option<i64>{some(42)}; f([1/0])`, "Option<i64>"},
		{`struct Box<T>{value:T}; let x:Box<Array<i64>>=Box<Array<i64>>{value:[42]}; x.value`, "Array<i64>"},
		{`struct Node{children:Array<Node>}; Node{children:[]}`, "Node"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	reject(t, `let x:HashMap<Array<i64>,i64>={}`, "HashMap key type must be hashable")
	reject(t, `let x:Option<i64>=42`, "cannot assign")
	reject(t, `let x:Tensor<i64,2>=[1,2]`, "cannot assign")
	reject(t, `let x:Tensor<i64,1>=[1;2]`, "cannot assign")
	reject(t, `let x:Matrix<i64>=[[1,2],[3,4]]`, "cannot assign")
	reject(t, `let x:Array<Array<i64>>=[1,2;3,4]`, "cannot assign")
}

// Clients can pass an AST to Check without going through the source parser.
// An empty group must not silently become Unit, nor can a named collection
// acquire a rank by carrying the Tensor-specific metadata.
func TestNamedTypeASTValidation(t *testing.T) {
	for _, tc := range []struct {
		name, source, message string
		modify                func(*ast.TypeExpression)
	}{
		{"empty group", "let x:(Unit)=()", "expected one type inside parentheses", func(a *ast.TypeExpression) { a.Arguments = nil }},
		{"tuple as group", "let x:(i64)=1", "expected one type inside parentheses", func(a *ast.TypeExpression) { a.Arguments = append(a.Arguments, a.Arguments[0]) }},
		{"rank on array", "let x:Array<i64>=[1]", "invalid type arguments for Array", func(a *ast.TypeExpression) { a.TensorRank = "1" }},
		{"invalid rank", "let x:Tensor<i64>=[1]", "invalid type arguments for Tensor", func(a *ast.TypeExpression) { a.TensorRank = "65" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(tc.source))
			program := p.ParseProgram()
			if d := p.Diagnostics(); len(d) > 0 {
				t.Fatal(d)
			}
			ann := program.Statements[0].(*ast.LetStatement).Name.Annotation
			tc.modify(ann)
			got := typecheck.Check(program, nil)
			if got.Next != nil {
				t.Fatal("malformed annotation produced an accepted type state")
			}
			if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, tc.message) {
				t.Fatalf("expected %q, got %v", tc.message, got.Diagnostics)
			}
		})
	}
}
