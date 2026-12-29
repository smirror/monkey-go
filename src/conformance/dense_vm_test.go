package conformance

import (
	"strings"
	"testing"
)

func TestCheckedDenseSequenceVM(t *testing.T) {
	for source, want := range map[string]string{
		`let t=Tensor.zeros<u8>([2,3,4]);(t.shape(),t.size(),t.rank(),t.get(0,1,2))`:                          "([2, 3, 4], 24, 3, Some(0))",
		`let t=Tensor.zeros<f32>([]);(t.rank(),t.size(),t.get([]),t.flatten())`:                               "(0, 1, Some(0.0), [0.0])",
		`let t:Tensor<i64>=[1,2;3,4];(Tensor.narrow<Matrix<i64>>(t),Tensor.narrow<Array<i64>>(t))`:            "(Some([1, 2; 3, 4]), None)",
		`let t:Tensor<i64>=[1,2];t.matmul([2;3])`:                                                             "Ok(Tensor(shape=[1], values=[8]))",
		`let s=[2,2];[1,2,3,4].reshape(s)`:                                                                    "Ok(Tensor(shape=[2 2], values=[1, 2, 3, 4]))",
		`let a=some(ok([1,2]));let b:Option<Result<Tensor<i64>,String>>=a;b`:                                  "Some(Ok(Tensor(shape=[2], values=[1, 2])))",
		`fn f<T>(a:Array<T>)->Tensor<T>{a};f([42])`:                                                           "Tensor(shape=[1], values=[42])",
		`let mut n=0; let b=Tensor.zeros<i64>([2,2,1]).map(fn(x){n+=1;n});(b.transpose([1,0,2]).flatten(),n)`: "([1, 3, 2, 4], 4)",
		`[1,2;3,4].map(fn(x){x*2}).sliceAxis(1,0,1).toArray()`:                                                "[[2], [6]]",
		`[[1,2],[3,4]].toMatrix()`:                                                                            "Ok([1, 2; 3, 4])",
		`[1,2;3,4].transpose().get([0,1])`:                                                                    "Some(3)",
		`[1,2].matmul([3,4])`:                                                                                 "Ok(Tensor(shape=[], values=[11]))",
		`[1,2;3,4].matmul([5,6])`:                                                                             "Ok([17, 39])",
		`let b=Tensor.zeros<i64>([2,2,1]); [2,3;].broadcastTo([2,1,2]).unwrapOr(b).matmul(b.map(fn(x){x+2}))`: "Ok(Tensor(shape=[2 1 1], values=[10, 10]))",
		`[1,2;3,4].sum(0)`:                 "[4, 6]",
		`Tensor.zeros<u128>([2,0]).sum(1)`: "[0, 0]",
		`Tensor.zeros<u128>([2,0]).min(1)`: "Err(empty reduction axis)",
		`[1,2;3,4].max(1)`:                 "Ok([2, 4])",
		`[1,2].add([3,4])`:                 "Ok([4, 6])",
		`[5,2].sub([3,4])`:                 "Ok([2, -2])",
		`[1,2].mul([3,4])`:                 "Ok([3, 8])",
		`[6,8].div([3,4])`:                 "Ok([2, 2])",
		`[1,2;3,4].add([1,2]).isOk()`:      "false",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestFixedRankAndUnionSelection(t *testing.T) {
	for source, want := range map[string]string{
		`let t:Tensor<i64>=[1,2;3,4];(Tensor.narrow<Matrix<i64>>(t),Tensor.narrow<Array<i64>>(t))`: "(Some([1, 2; 3, 4]), None)",
		`let t:Tensor<Option<i64>>=[some(42)];Tensor.narrow<Array<Option<i64>>>(t)`:                "Some([Some(42)])",
		`let a:Array<i64>|Tensor<i64>=[1];type(a)`:                                                 "ARRAY",
		`let a:Tensor<i64>|Tensor<String>=[1];type(a)`:                                             "TENSOR",
		`fn f<T>(t:Tensor<T>)->Option<Matrix<T>>{Tensor.narrow<Matrix<T>>(t)};f([42;])`:            "Some([42;])",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
	for source, message := range map[string]string{
		`let r=ok([1]); let x:Result<Tensor<i64>,Bool>|Result<Tensor<i64>,String>=r`: "ambiguous Tensor widening",
		`let a=[1];let t:Tensor<i64|String>=a`:                                       "cannot assign",
		`let a:Tensor<i64>=[1];let x:Array<i64>=a`:                                   "cannot assign",
		`let a:Tensor<i64>=[1];Tensor.narrow<Array<Bool>>(a)`:                        "cannot assign",
	} {
		got := compareChecked(t, "print(0);"+source)
		if got.Stdout != "" {
			t.Errorf("ran before checking %s: %q", source, got.Stdout)
		}
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, message) {
			t.Errorf("%s: %+v", source, got)
		}
	}
}

func TestCheckedDenseFailures(t *testing.T) {
	for _, source := range []string{
		"Tensor.zeros<i64>([-1])",
		"Tensor.zeros<i64>([1048577])",
		"[9223372036854775807,1].matmul([1,1])",
		"[1,2;3,4].transpose([1,1])",
		"[1,2;3,4].sum(4)",
		"[1,2;3,4].map(fn(x){print(x);1/(x-2)})",
	} {
		if got := compareChecked(t, source); len(got.Diagnostics) != 1 {
			t.Fatal(source, got)
		}
	}
}
func TestCoordinateEvaluation(t *testing.T) {
	for source, want := range map[string]string{
		`let mut m=[1,2;3,4];let old=m;m[-1,-2]+=5;(m[1,0],old[1,0])`:                       "(8, 3)",
		`let mut x=Tensor.zeros<i64>([2,1,2]);let old=x;x[1,0,-1]=42;(x[1,0,1],old[1,0,1])`: "(42, 0)",
		`let a=[1,2;3,4];a[4,1/0]`:                                                 "None",
		`let t:Tensor<i64>=[1,2];t[1/0,1/0]`:                                       "None",
		`let v:Tensor<i64>=[7];v[0]`:                                               "7",
		`let v=Tensor.zeros<i64>([1,2,3]);v[0,7,1/0]`:                              "None",
		`let a=[[some(1),none()]];a[0,1]`:                                          "None",
		`let a=[[1],[2]];a[42,1/0]`:                                                "None",
		`let a={"x":[[1],[2]]};a["x",1,0]`:                                         "2",
		`let a={"x":[[1],[2]]};a["missing",1/0,0]`:                                 "None",
		`let mut a=[[1,2;3,4]];a[0,1,1]*=5;a[0,1,1]`:                               "20",
		`let mut h={"x":Tensor.zeros<i64>([1,2,3])};h["x",0,1,2]+=42;h["x",0,1,2]`: "42",
		`let a=[1,2;3,4];let mut n=0;let i=fn(){n+=1;n-1};(a[i(),i()],n)`:          "(2, 2)",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestFailedDenseUpdateStopsBeforeRHS(t *testing.T) {
	for _, source := range []string{
		`let mut m=[1,2;3,4];m[9,1/0]=1/0`,
		`let mut t:Tensor<i64>=[1];t[1/0,1/0]=1/0`,
		`let mut t=Tensor.zeros<i64>([2,2,2]);t[0,9,1/0]+=1/0`,
	} {
		t.Run(source, func(t *testing.T) {
			got := compareChecked(t, source)
			if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "update index out of range") {
				t.Fatal(got.Diagnostics)
			}
		})
	}
}
func TestDenseModuleAcrossSubmissions(t *testing.T) {
	c := Case{Name: "dense module", Entry: "entry.mk", Modules: map[string]string{
		"grid.mk": `fn make()->Tensor<i64>{[1,2;3,4]};fn add(x:i64){x+1};fn narrow<T>(v:Tensor<T>)->Option<Matrix<T>>{Tensor.narrow<Matrix<T>>(v)};{"make":make,"narrow":narrow,"add":add}`,
	}, Steps: []Step{
		{File: "entry.mk", Source: `let lib=import("grid.mk");let mut grid=lib.make();let old=grid;lib.add(41)`, Want: Outcome{Value: &Value{"INTEGER", "42"}}},
		{File: "entry.mk", Source: `grid[0,1]+=40;lib.narrow(grid)`, Want: Outcome{Value: &Value{"OPTION", "Some([1, 42; 3, 4])"}}},
		{File: "entry.mk", Source: `(old.get(0,1),grid.shape(),grid[0,1])`, Want: Outcome{Value: &Value{"TUPLE", "(Some(2), [2, 2], 42)"}}},
	}}
	for _, factory := range []Factory{checkedInterpreter, checkedVM} {
		if err := c.Run(factory); err != nil {
			t.Fatal(err)
		}
	}
}
