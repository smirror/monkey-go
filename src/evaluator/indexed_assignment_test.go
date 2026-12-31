package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestIndexedUpdatesPreserveAliases(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=[[1,2]]; let mut b=a; b[0, 0]=99; (a,b)", "([[1, 2]], [[99, 2]])"},
		{"let a={\"k\":[1,2]}; let mut b=a; b[\"k\", -1]+=40; (a[\"k\"],b[\"k\"])", "([1, 2], [1, 42])"},
		{"let mut a={}; a[\"x\"]=40; a[\"x\"]+=2", "42"},
		{"let mut a={\"x\":none()}; a[\"x\"]=42; a[\"x\"]", "42"},
		{"let mut a=[17]; let mut n=0; let idx=fn(){n+=1;0}; a[idx()]%=5; (a,n)", "([2], 1)"},
		{"let mut a=[0]; a[0]=42", "42"},
		{"let a=[1]; let f=fn(mut x){x[0]=42; x}; (a,f(a))", "([1], [42])"},
		{"let mut a=[[0]]; let mut n=0; let idx=fn(){n+=1;0}; a[idx(), idx()]=42; (a,n)", "([[42]], 2)"},
		{"let mut a=[1,2]; a[0]=if (true){a=[9,9];42}else{0}; a", "[42, 2]"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
				t.Fatal(got)
			}
		})
	}
}

func TestIndexedUpdateErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=[1]; a[0]=2", "cannot assign to immutable binding: a"},
		{"let mut a=[1]; a[2]=42", "array update index out of range"},
		{"let mut a=[1]; a[true]=42", "array index must be INTEGER, got BOOLEAN"},
		{"let mut a={}; a[\"x\"]+=1", "missing HashMap key in update path"},
		{"let mut a={}; a[\"x\", 0]=1", "missing HashMap key in update path"},
		{"let mut a={}; a[[1]]=2", "unusable as hash key: ARRAY"},
		{"let mut a=\"x\"; a[0]=\"y\"", "indexed update requires ARRAY or HASHMAP"},
		{"let mut a=[1]; a[0]/=0", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestIndexedUpdateFailureRetainsOriginalAndSkipsRHS(t *testing.T) {
	env := object.NewEnvironment()
	p := expandMacroProgram(t, "let mut a=[1]; let mut n=0; a[2]=(n+=1)", object.NewEnvironment())
	got := Eval(p, env)
	if _, ok := got.(*object.Error); !ok {
		t.Fatal("missing diagnostic")
	}
	value, _ := env.Get("a")
	if value.Inspect() != "[1]" {
		t.Fatal("failed update changed root")
	}
	n, _ := env.Get("n")
	testIntegerObject(t, n, 0)
}

func TestIndexedUpdateMacroTarget(t *testing.T) {
	source := "let at=macro(x){x[0]}; let mut a=[1]; at(a)=42; a[0]"
	p := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(p, object.NewEnvironment()), 42)
}

func TestMultidimensionalReadEvaluationOrder(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let mut n=0; let idx=fn(){n+=1;0}; let matrix=[[42]]; (matrix[idx(),idx()],n)", "(42, 2)"},
		{"let mut n=0; let idx=fn(){n+=1;0}; let matrix=[[42]]; (matrix[8,idx()],n)", "(None, 0)"},
		{"let matrix=[[[42]]]; matrix[-1,-1,-1]", "42"},
		{"let matrix=[[1],[2,3]]; matrix[0,1]", "None"},
		{"let matrix=[[fn(x){x}]]; let i=0; let j=0; matrix[i,j](42)", "42"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
