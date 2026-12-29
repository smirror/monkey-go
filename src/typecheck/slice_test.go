package typecheck_test

import "testing"

func TestSliceStaticTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2,3][1:]", "Array<i64>"},
		{"[[1,2]][0][:]", "Union<Array<i64>,None>"},
		{"[1,2;3,4][:,1:]", "Matrix<i64>"},
		{"let m:Matrix<u8>=[1;2][:,:]; m", "Matrix<u8>"},
		{"let f=fn(a:Array<Array<i64>>,i:i64){a[i][:]};f([[1]],0)", "Union<Array<i64>,None>"},
		{"let f=fn(a:Array<Array<i64>>)->i64{a[9][if true{return 1}else{return 2}:];42};f([])", "i64"},
		{"[1,2][:0]", "Array<i64>"},
		{"let a:Array<String>=[][:]; a", "Array<String>"},
		{"\"日本\"[-1:]", "String"},
		{"[1,\"a\"][:]", "Array<Union<String,i64>>"},
		{"let f=fn<T>(a:Array<T>)->Array<T>{a[:1]}; f([42])", "Array<i64>"},
		{"let f=fn(x:Option<i64>)->Option<Array<i64>>{some([1,2][x?:])}; f(some(0))", "Option<Array<i64>>"},
		{"let f=fn()->i64{[1,2][if(true){return 42}else{0}:];0}; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestSliceStaticRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"42[:]", "cannot slice"},
		{"[1;2][:]", "cannot slice"},
		{"[1,2][true:]", "cannot assign Bool to i64"},
		{"[[1]][0][:false]", "cannot assign Bool to i64"},
		{"[1;2][:,:true]", "cannot assign Bool to i64"},
		{"[1][:,:]", "two-axis slice requires Matrix"},
		{"[some([1])][0][:]", "cannot slice"},
		{"let mut m=[1;2];m[:,:]=m", "left side of assignment"},
		{"\"abc\"[:false]", "cannot assign Bool to i64"},
		{"let mut a=[1,2]; a[:]=[3]", "left side of assignment"},
		{"const a=[1,2][:]", "not allowed in a constant expression"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
