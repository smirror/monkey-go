package typecheck_test

import "testing"

func TestIndexedAssignmentTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let mut a=[[1,2]]; a[0, 0]=42", "i64"},
		{"let mut a=[[1,2]]; a[0, 0]+=42; a", "Array<Array<i64>>"},
		{"let mut a:HashMap<String,i64>={}; a[\"x\"]=42", "i64"},
		{"let mut a:HashMap<String,Array<f64>>={\"x\":[1]}; a[\"x\", -1]=42; a", "HashMap<String,Array<f64>>"},
		{"let mut a:Array<Option<i64>>=[none()]; a[0]=some(42); a", "Array<Option<i64>>"},
		{"let f=fn(mut a:Array<i64>)->i64{a[0]=42}; f([1])", "i64"},
		{"let f=fn<T>(mut a:Array<T>,x:T)->Array<T>{a[0]=x; a}; f([1],42)", "Array<i64>"},
		{"let f=fn()->i64{let mut a=[1]; a[if (true){return 42;} else{return 0;}]=1; 0}; f()", "i64"},
		{"let f=fn()->i64{let mut a=[1]; a[0]=if (true){return 42;}else{return 0;};0}; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestIndexedAssignmentRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=[1]; a[0]=2", "immutable binding"},
		{"let mut a=[1]; a[0]=true", "cannot assign Bool to i64"},
		{"let mut a=[1]; a[false]=2", "cannot assign Bool to i64"},
		{"let mut a={\"x\":1}; a[1]=2", "cannot assign i64 to String"},
		{"let mut a={\"x\":1}; a[\"x\"]=\"bad\"", "cannot assign String to i64"},
		{"let mut a=[1]; a[0, 0]=2", "cannot update indexed storage of i64"},
		{"let mut a=[1]; a[0]+=2.0", "cannot assign f64 to i64"},
		{"let mut a=(1,); a[0]=2", "cannot update indexed storage of Tuple"},
		{"let mut a=\"x\"; a[0]=\"y\"", "cannot update indexed storage of String"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestMultidimensionalReadTypes(t *testing.T) {
	checkType(t, "let matrix=[[1,2]]; matrix[0,1]", "Union<None,i64>")
	checkType(t, "let tensor=[[[1]]]; tensor[0,0,0]", "Union<None,i64>")
	checkType(t, "let h={\"x\":[1]}; h[\"x\",0]", "Union<None,i64>")
	reject(t, "let matrix=[[1]]; matrix[0,true]", "cannot assign Bool to i64")
	reject(t, "let matrix=[[some(1)]]; matrix[0,0,0]", "cannot index Option")
}

func TestStaticallyAbsentIntermediateSubscript(t *testing.T) {
	checkType(t, "let t=([[1]],); t[9,0,0]", "None")
	checkType(t, "let t=([[1]],); t[0,0,0]", "Union<None,i64>")
}
