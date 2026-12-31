package typecheck_test

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"strings"
	"testing"
)

func TestConstantTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"const a=1+2*3; a", "i64"},
		{"const a:f64=42; a", "f64"},
		{"const a:f64=-42; a", "f64"},
		{"const a=1; const b=a+2; b", "i64"},
		{"const a=1; const a=a+2; a", "i64"},
		{"const a=if (true) {1} else {\"x\"}; a", "Union<String,i64>"},
		{"const a=if (false) {1/0} else {42}; a", "i64"},
		{"const a=false && (1/0==0); a", "Bool"},
		{"const a=true || (1/0==0); a", "Bool"},
		{"const a=[1,2]; a", "Array<i64>"},
		{"const a:Array<f64>=[1,2]; a", "Array<f64>"},
		{"const a:Tuple<f64,String>=(1,\"a\"); a", "Tuple<f64,String>"},
		{"const a:Matrix<f64>=[1,2;3,4]; a", "Matrix<f64>"},
		{"const a:Array<i64>=[]; a", "Array<i64>"},
		{"const a=(); a", "Unit"},
		{"const a=2; let f=fn()->i64{const b=a+1; b}; f()", "i64"},
		{"let twice=macro(x){x+x}; const a=twice(21); a", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestConstantRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=1; const b=a", "previously declared constants"},
		{"let mut a=1; const b=a", "previously declared constants"},
		{"const a=1; let a=2; const b=a", "previously declared constants"},
		{"const a=a+1", "identifier not found: a"},
		{"const a=b; const b=a", "identifier not found: b"},
		{"const a=1; a=2", "immutable binding"},
		{"const a=[1]; a[0]=2", "immutable binding"},
		{"const a=some(1)", "not allowed in a constant expression"},
		{"const a=print(1)", "not allowed in a constant expression"},
		{"const a=read_file(\"x\")", "not allowed in a constant expression"},
		{"const a=[1].len()", "not allowed in a constant expression"},
		{"const a=fn(x:i64){x}", "not allowed in a constant expression"},
		{"const a=macro(x){x}", "not allowed in a constant expression"},
		{"let mut n=1; const a=(n=2)", "not allowed in a constant expression"},
		{"const a=false && (print(1)==())", "not allowed in a constant expression"},
		{"let n=1; const a=if (false){n}else{0}", "previously declared constants"},
		{"const a=if (true){let n=1;n}else{0}", "require one expression"},
		{"const a=if (true){1}", "require one expression"},
		{"const a=1/0", "constant evaluation: division by zero"},
		{"const a=9223372036854775807+1", "constant evaluation: integer overflow"},
		{"const a=1e308*1e308", "constant evaluation: non-finite float value"},
		{"const a:f64=1+2", "cannot assign i64 to f64"},
		{"const a:f64=9007199254740993", "not exactly representable"},
		{"const a=[]", "cannot infer const type"},
		{"let f=fn(x:i64)->i64{const a=x;a}; f(1)", "previously declared constants"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestConstantExpansionLimits(t *testing.T) {
	var source strings.Builder
	source.WriteString("const a0=[1];")
	for i := 1; i <= 16; i++ {
		fmt.Fprintf(&source, "const a%d=[a%d,a%d];", i, i-1, i-1)
	}
	reject(t, source.String(), "evaluation limit")
	reject(t, "const huge=\""+strings.Repeat("x", 65537)+"\";", "constant string exceeds evaluation limit")
}

func TestFoldedConstantIsCopiedForEachConsumer(t *testing.T) {
	s := engine.NewTypeSession()
	r := s.Analyze("constant.mk", "const a=[1+2,4];")
	if r.Next == nil {
		t.Fatal(r.Diagnostics)
	}
	node := r.Analysis.Program.Statements[0].(*ast.LetStatement)
	first, ok := r.ConstantInitializer(node)
	if !ok {
		t.Fatal("missing folded value")
	}
	array := first.(*ast.ArrayLiteral)
	array.Elements[0].(*ast.IntegerLiteral).Value = 99
	second, ok := r.ConstantInitializer(node)
	if !ok || second.(*ast.ArrayLiteral).Elements[0].(*ast.IntegerLiteral).Value != 3 {
		t.Fatal("folded constant storage leaked to caller")
	}
}
