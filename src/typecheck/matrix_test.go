package typecheck_test

import "testing"

func TestMatrixTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[[1,2],[3]]", "Array[Array[i64]]"},
		{"[1,2;3,4]", "Matrix[i64]"},
		{"[1;]", "Matrix[i64]"},
		{"[1,true;3,false]", "Matrix[Union[Bool,i64]]"},
		{"let m:Matrix[f64]=[1,2;3,4]; m", "Matrix[f64]"},
		{"let m:Matrix[f64]=[[1,2],[3,4]]; m", "Matrix[f64]"},
		{"let f=fn[T](m:Matrix[T])->Matrix[T]{m}; f([[1],[2]])", "Matrix[i64]"},
		{"let m=[1,2;3,4]; m[0,1]", "Union[None,i64]"},
		{"let m=[[1;2]]; m[0,1,0]", "Union[None,i64]"},
		{"let mut m=[1,2;3,4]; m[0,1]+=3; m", "Matrix[i64]"},
		{"[1;2].shape()", "Tuple[i64,i64]"},
		{"[1;2].toArray()", "Array[Array[i64]]"},
		{"[[1,2],[3]].toMatrix()", "Result[Matrix[i64],String]"},
		{"[none();].get(0,0)", "Option[None]"},
		{"let f=fn[T](m:Matrix[T])->Matrix[T]{m}; f([1;2])", "Matrix[i64]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestMatrixTypeRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2;3]", "matrix rows must have equal length"},
		{"let m:Matrix[i64]=[[1,2],[3]];", "nonempty rectangular literal rows"},
		{"let a=[[1,2],[3,4]]; let m:Matrix[i64]=a;", "cannot assign"},
		{"let m:Matrix[i64]=[1,true;2,3];", "cannot assign Bool to i64"},
		{"let m=[1;2]; m[0]", "exactly two coordinates"},
		{"let m=[1;2]; m[0,0,0]", "exactly two coordinates"},
		{"let m=[1;2]; m[0,true]", "cannot assign Bool to i64"},
		{"let m=[1;2]; m[0,0]=42", "immutable binding"},
		{"let mut m=[1;2]; m[0,0]=true", "cannot assign Bool to i64"},
		{"let mut m=[1;2]; m[0]=[3]", "exactly two coordinates"},
		{"[1;2].get(0)", "exactly two coordinates"},
		{"[1].get(0,0)", "three-argument get requires Matrix"},
		{"[1,2].toArray()", "requires Matrix"},
		{"[1,2].toMatrix()", "requires Array[Array[T]]"},
		{"[1,2].shape()", "requires Matrix"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
