package evaluator

import (
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"testing"
)

func TestDestructureRuntime(t *testing.T) {
	for _, source := range []string{
		"let (x,y) = (40,2); x+y",
		"let ((x,_),()) = ((42,true),()); x",
		"let (x,) = (42,); x",
		"let mut (x,y) = (40,1); y+=1; x+y",
		"let x = 40; let (x,y) = (x,2); x+y",
		"let x=42; let f=fn(){x}; let (x,_)=(1,2); f()",
		"let mut n=0; let next=fn(){n+=1;(40,2)}; let (x,y)=next(); x+y+n-1",
		"let f=fn(){ let (x,y)=if (true){return 42;} else {(1,2)}; 0 }; f()",
	} {
		t.Run(source, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, source), 42) })
	}
}

func TestDestructureRuntimeFailures(t *testing.T) {
	checkOperatorError(t, "let (x,y) = (1,);", "tuple destructuring pattern does not match value")
	checkOperatorError(t, "let (x,y) = (1,1/0);", "division by zero")
	checkOperatorError(t, "let (x,y): Tuple[i64,i64] = (1,2);", "type annotations require static checking (not yet implemented)")
	checkOperatorError(t, "let (x,y) = (1,2); x=3", "cannot assign to immutable binding: x")
}

func TestDestructureDoesNotPartiallyInstallBindings(t *testing.T) {
	env := object.NewEnvironment()
	env.Set("x", &object.Integer{Value: 42})
	p := parser.New(lexer.New("let (x,(y,z)) = (1,(2,));"))
	result := Eval(p.ParseProgram(), env)
	if _, ok := result.(*object.Error); !ok {
		t.Fatal("expected shape diagnostic")
	}
	value, _ := env.Get("x")
	testIntegerObject(t, value, 42)
	if _, ok := env.Get("y"); ok {
		t.Fatal("partial binder installed")
	}
}

func TestMacroTupleDestructure(t *testing.T) {
	source := "let m=macro(v){let (a,b)=v; a+b}; let a=100; m((40,2))"
	p := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(p, object.NewEnvironment()), 42)
}


func TestExpandedDuplicateDestructureIsAtomic(t *testing.T) {
	source := "let m = macro(a: ident, b: ident) { let (a,b)=(1,2); }; m(x,x)"
	p := expandMacroProgram(t, source, object.NewEnvironment())
	env := object.NewEnvironment()
	env.Set("x", &object.Integer{Value: 42})
	result := Eval(p, env)
	failure, ok := result.(*object.Error)
	if !ok {
		t.Fatal("duplicate expanded binding accepted")
	}
	if failure.Message != "duplicate pattern binding: x" {
		t.Fatal(failure.Message)
	}
	value, _ := env.Get("x")
	testIntegerObject(t, value, 42)
}
