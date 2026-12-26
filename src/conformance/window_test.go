package conformance

import "testing"

func TestIndexedAndMatrixSlices(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"row", `let a=[[1,2,3],[4,5]];(a[0][:],a[-1][1:],a[0][:-1])`, "([1, 2, 3], [5], [1, 2])"},
		{"absent", `let a=[[1]];a[9][1/0:1/0]`, "None"},
		{"unicode", `let m={"key":"猿🙂"};(m["key"][-1:],m["other"][1/0:])`, "(🙂, None)"},
		{"nested", `let a=[[[1,2]]];(a[0][0][:],a[0,1][1/0:])`, "([1, 2], None)"},
		{"bounds order", `let mut n=0;let mark=fn(i:i64){n=n*10+i;0};let a=[[1]];(a[mark(1)][mark(2):mark(3)],n,a[9][mark(4):mark(5)],n)`, "([], 123, None, 123)"},
		{"matrix", `let m=[1,2,3,4;5,6,7,8;9,10,11,12;13,14,15,16];m[0:3,0:3]`, "[1, 2, 3; 5, 6, 7; 9, 10, 11]"},
		{"open", `let m=[1,2,3;4,5,6];(m[:,:],m[-1:,-2:],m[:-1,1:99])`, "([1, 2, 3; 4, 5, 6], [5, 6;], [2, 3;])"},
		{"empty", `let m=[1,2,3;4,5,6];(m[2:1,:],m[:,:0],m[4:,4:])`, "(Matrix(0, 3), Matrix(2, 0), Matrix(0, 0))"},
		{"transpose", `let m=[1,2,3;4,5,6];m.transpose()[1:, :][:,1:]`, "[5; 6]"},
		{"snapshot", `let mut m=[1,2;3,4];let a=m[:,0:1];m[0,0]=9;(a,m)`, "([1; 3], [9, 2; 3, 4])"},
		{"matrix order", `let mut n=0;let mark=fn(i:i64){n=n*10+i;0};let m=[1,2;3,4];m[mark(1):mark(2),mark(3):mark(4)];n`, "1234"},
		{"indexed matrix", `let a=[[1,2;3,4]];(a[0][:,1:],a[9][:,1/0:])`, "([2; 4], None)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkValue(t, tc.source, tc.want)
			checkValue(t, formatted(t, "window.mk", tc.source), tc.want)
		})
	}
}
