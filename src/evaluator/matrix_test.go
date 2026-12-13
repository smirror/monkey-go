package evaluator

import "testing"

func TestMatrixUncheckedEvaluation(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=[1,2;3,4]; a[1,-1]", "4"},
		{"let a=[1;2]; let mut b=a; b[1,0]=42; (a,b)", "([1; 2], [1; 42])"},
		{"[1,2;3,4]==[1,2;3,4]", "true"},
		{"[1,2;]!=[1;2]", "true"},
		{"[1,2;]!=[[1,2]]", "true"},
		{"let a=[1;2]; a[8,0]", "None"},
		{"let a=[1;2]; a[0,8]", "None"},
		{"[1,2;].shape()", "[1, 2]"},
		{"[1,2].shape()", "[2]"},
		{"[].shape()", "[0]"},
		{"[[1],[2,3]].shape()", "[2]"},
		{"[1;2].toArray()", "[[1], [2]]"},
		{"[[1],[2]].toMatrix()", "Ok([1; 2])"},
		{"[[1,2],[3]].toMatrix()", "Err(matrix requires rectangular rows)"},
		{"[].toMatrix()", "Ok(Matrix(0, 0))"},
		{"[none();].get(0,0)", "Some(None)"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t,tc.source).Inspect(); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
	for _, tc := range []struct{ source, want string }{
		{"let a=[1;2]; a[0]", "matrix subscript requires exactly two coordinates"},
		{"let a=[1;2]; a[0,0,0]", "matrix subscript requires exactly two coordinates"},
		{"let a=[1;2]; a[0,true]", "matrix index must be INTEGER, got BOOLEAN"},
		{"let mut a=[1;2]; a[0,9]=42", "matrix update index out of range"},
		{"let mut a=[1;2]; a[0]=42", "matrix subscript requires exactly two coordinates"},
		{"let a=[1;2]; a[0,0]=42", "cannot assign to immutable binding: a"},
		{"[1;2].get(0)", "get(Matrix, row, column) requires exactly two coordinates"},
		{"[1;2].get(0,true)", "matrix indices must be INTEGER"},
		{`"abc".shape()`, "shape requires Array, Matrix or Tensor"},
		{"[1,2].toMatrix()", "to_matrix requires an array of arrays"},
	} {
		t.Run(tc.source,func(t *testing.T){checkOperatorError(t,tc.source,tc.want)})
	}
}
