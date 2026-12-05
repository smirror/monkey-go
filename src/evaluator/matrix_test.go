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
		{"shape([1,2;])", "(1, 2)"},
		{"to_array([1;2])", "[[1], [2]]"},
		{"to_matrix([[1],[2]])", "Ok([1; 2])"},
		{"to_matrix([[1,2],[3]])", "Err(matrix requires nonempty rectangular rows)"},
		{"to_matrix([])", "Err(matrix requires nonempty rectangular rows)"},
		{"get([none();],0,0)", "Some(None)"},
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
		{"get([1;2],0)", "get(Matrix, row, column) requires exactly two coordinates"},
		{"get([1;2],0,true)", "matrix indices must be INTEGER"},
		{"shape([1,2])", "shape requires MATRIX"},
		{"to_matrix([1,2])", "to_matrix requires an array of arrays"},
	} {
		t.Run(tc.source,func(t *testing.T){checkOperatorError(t,tc.source,tc.want)})
	}
}
