package conformance

import (
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

const naturalMatrix = `struct Mat<const R, const C> { data: Matrix<i64> shape(R, C) }
fn product<const R, const K, const C>(a: Mat<R, K>, b: Mat<K, C>) -> Result<Mat<R, C>, String> {
    let values = a.data.matmul(b.data)?;
    ok(Mat<R, C> { data: values })
}
`

func TestNaturalMatrixProduct(t *testing.T) {
	const source = naturalMatrix + `
let a = Mat<2, 3> { data: [1, 2, 3; 4, 5, 6] };
let b = Mat<3, 4> { data: [1, 2, 3, 4; 5, 6, 7, 8; 9, 10, 11, 12] };
product(a, b)`
	checked := engine.AnalyzeTypes("matrix.mk", source)
	if len(checked.Diagnostics) != 0 || typecheck.Display(checked.Type) != "Result<Mat<2,4>,String>" {
		t.Fatalf("got %s: %v", typecheck.Display(checked.Type), checked.Diagnostics)
	}
	checkValue(t, source, "Ok(Mat {data: [38, 44, 50, 56; 83, 98, 113, 128]})")
	checkValue(t, naturalMatrix+`
let a = Mat<2,0>{data: Tensor.zeros<i64>([2,0])};
let b: Mat<0,4> = Mat{data: Tensor.zeros<i64>([0,4])};
product(a,b)`, "Ok(Mat {data: [0, 0, 0, 0; 0, 0, 0, 0]})")
}

func TestNaturalArgumentsRejectedBeforeExecution(t *testing.T) {
	for source, message := range map[string]string{
		`product(Mat<2,3>{data:Tensor.zeros<i64>([2,3])}, Mat<2,4>{data:Tensor.zeros<i64>([2,4])})`: "cannot assign Mat<2,4> to Mat<3,",
		`let x:Mat<3,2> = Mat<2,3>{data:Tensor.zeros<i64>([2,3])}`:                                  "cannot assign",
		`Mat{data:[1,2;]}`:                                               "requires a concrete runtime type",
		`Mat<i64,2>{data:[1,2;]}`:                                        "expected a nonnegative",
		`let n=1; Mat<n,2>{data:[1,2;]}`:                                 "expected a nonnegative",
		`Mat<9223372036854775808,2>{data:[1,2;]}`:                        "expected a nonnegative",
		`fn bad<const N>(x:N){x}`:                                        "is not a type",
		`fn bad<T>(x:Mat<T,2>){x}`:                                       "expected a nonnegative",
		`fn bad<const N>(x:Mat<N,2>)->Mat<1,2>{x}`:                       "cannot assign",
		`fn id<T>(x:T){x}; id<2>(1)`:                                     "is not a type",
		`fn make<const N>() -> Mat<N,2> {Mat<N,2>{data:[1,2;]}}; make()`: "cannot infer",
		`struct Bad<const N>{x: Matrix<i64>}`:                            "one shape dimension per axis",
		`struct Bad<const N>{x: Tensor<i64,3> shape(N,2)}`:               "one shape dimension per axis",
		`struct Bad<const N>{x: Tensor<i64,N> shape(N)}`:                 "is not a type",
		`struct Bad<const N>{x: Matrix<i64> shape(N,M)}`:                 "expected a nonnegative",
	} {
		t.Run(source, func(t *testing.T) {
			got := compareChecked(t, naturalMatrix+`print(0);`+source)
			if got.Stdout != "" || len(got.Diagnostics) == 0 {
				t.Fatalf("expected rejection before execution, got %+v", got)
			}
			if got.Diagnostics[0].Kind != "type" || !strings.Contains(got.Diagnostics[0].Message, message) {
				t.Fatalf("want static error %q, got %+v", message, got)
			}
		})
	}
}

func TestNaturalShapeChecks(t *testing.T) {
	for source, message := range map[string]string{
		`let m = [1,2,3;4,5,6]; Mat<2,3>{data:m.transpose()}`:                                                  "got [3 2], want [2 3]",
		`struct Square<const N>{m:Matrix<i64> shape(N,N)}; Square<2>{m:[1,2,3;4,5,6]}`:                              "got [2 3], want [2 2]",
		`Mat<0,3>{data:Tensor.zeros<i64>([0,4])}`:                                                              "got [0 4], want [0 3]",
		`fn make<const R,const C>(m:Matrix<i64>)->Mat<R,C>{Mat{data:m}}; make<1,2>([1,2;]); make<2,1>([1,2;])`: "got [1 2], want [2 1]",
		`let mut m = Mat<1,2>{data:[1,2;]}; m.data = [1;2]`:                                                    "got [2 1], want [1 2]",
		`let mut ms = [Mat<1,2>{data:[1,2;]}]; ms[0].data = [1;2]`:                                             "got [2 1], want [1 2]",
	} {
		t.Run(source, func(t *testing.T) {
			got := compareChecked(t, naturalMatrix+`print(0);`+source)
			if got.Stdout == "" {
				t.Fatalf("expected to reach construction or update, got %+v", got)
			}
			assertShapeFailure(t, got, message)
		})
	}
}

func TestNaturalSpecializations(t *testing.T) {
	checkValue(t, `struct Vec<T,const N>{data:Array<T> shape(N)}
fn copy<T,const N>(x:Vec<T,N>)->Vec<T,N>{Vec<T,N>{data:x.data}}
let a = Vec<i64,0x2>{data:[1,2]}; let b = Vec<i64,0>{data:[]};
(copy(a)==a,copy<i64,0>(b)==b,copy(a).data)`, "(true, true, [1, 2])")
	checkValue(t, `struct Scalar<const N>{x:Tensor<i64,0> shape()}; Scalar<7>{x:Tensor.zeros<i64>([])}.x.rank()`, "0")
	checkValue(t, `struct Cube<const N>{x:Tensor<i64,3> shape(N,1,N)}; Cube<2>{x:Tensor.zeros<i64>([2,1,2])}.x.shape()`, "[2, 1, 2]")
	checkValue(t, `struct Tag<const N>{}; enum Item<const N>{Some(Tag<N>)}; fn wrap<const N>(t:Tag<N>){Item.Some(t)}; (wrap(Tag<2>{})==wrap(Tag<3>{}), Tag<2>{}==Tag<0b10>{})`, "(false, true)")
	checkValue(t, naturalMatrix+`let mut x=Mat<1,2>{data:[1,2;]}; x.data=[3,4;]; x.data[0,1]=5; x.data`, "[3, 5;]")
}

func TestNaturalInheritedAndQuantifiedBinders(t *testing.T) {
	// Identical callable signatures must still select different owner layouts.
	checkValue(t, naturalMatrix+`
impl Mat { check(m:Matrix<i64>) -> Bool { let x=Mat<R,C>{data:m}; x.data==m } }
(Mat<1,2>.check([1,2;]), Mat<2,1>.check([1;2]))`, "(true, true)")
	checkValue(t, naturalMatrix+`
impl Mat {
    copy(self) -> Mat<R,C> { Mat<R,C>{data:self.data} }
    build(m: Matrix<i64>) -> Mat<R,C> { Mat{data:m} }
}
fn apply(f:fn<const X,const Y>(Mat<X,Y>)->Mat<X,Y>, m:Mat<1,2>) { f(m) }
fn identity<const R,const C>(x: Mat<R,C>) { x }
let a=Mat<1,2>.build([1,2;]); apply(identity,a.copy()).data`, "[1, 2;]")
}

func TestNaturalNegativeAndExpressionArguments(t *testing.T) {
	for _, source := range []string{
		`let m: Mat<-1,2> = Mat{data:[1,2;]}`,
		`Mat<-1,2>{data:[1,2;]}`,
		`Mat<1+1,2>{data:[1,2;3,4]}`,
		`fn tag<const N>() -> Mat<1,N>{Mat{data:[1,2;]}}; tag<-1>()`,
	} {
		got := compareChecked(t, naturalMatrix+`print(0);`+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(source, got)
		}
	}
}

func assertShapeFailure(t *testing.T, got Outcome, message string) {
	t.Helper()
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].Kind != "runtime" {
		t.Fatalf("expected one runtime diagnostic, got %+v", got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, message) {
		t.Fatalf("want shape error %q, got %+v", message, got)
	}
}

func TestNaturalFailedUpdatePreservesValue(t *testing.T) {
	run := checkedPair(t, Case{Name: "shape update"})
	setup := run(Step{File: "shape.mk", Source: `struct Vec<const N>{data:Array<i64> shape(N)}; let mut xs=[Vec<2>{data:[1,2]}];`})
	if len(setup.Diagnostics) != 0 {
		t.Fatal(setup)
	}
	failed := run(Step{File: "shape.mk", Source: `xs[0].data = [9]`})
	assertShapeFailure(t, failed, "shape mismatch for Vec.data: got [1], want [2]")
	out := run(Step{File: "shape.mk", Source: `xs`})
	if len(out.Diagnostics) != 0 || out.Value == nil {
		t.Fatal(out)
	}
	if out.Value.Inspect != "[Vec {data: [1, 2]}]" {
		t.Fatalf("failed update changed xs: %s", out.Value.Inspect)
	}
}
