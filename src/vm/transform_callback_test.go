package vm

import (
	"testing"

	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/evaluator"
	"monkey-go/src/lexer"
	"monkey-go/src/methods"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"monkey-go/src/types"
)

func TestTransformRuntimeCallbacks(t *testing.T) {
	for _, m := range methods.Transforms() {
		checkTransformCallbacks(t, m)
	}
	t.Run("map/Err", func(t *testing.T) { checkInvalidTransform(t, "let r:Result<i64,Bool>=err(true);r", methods.Map, true) })
}

func checkTransformCallbacks(t *testing.T, m methods.Transform) {
	t.Helper()
	sources := map[types.Kind]string{
		types.Array: "[1]", types.Matrix: "[1,2;3,4]", types.Tensor: "Tensor.zeros<i64>([1,1,1])",
		types.Iterator: "[1].iter()", types.Stream: "inputStream()", types.Option: "some(1)",
		types.None: "none()", types.Result: "let r:Result<i64,Bool>=ok(1);r",
	}
	for _, kind := range m.Receivers {
		source := sources[kind]
		t.Run(m.Name+"/"+source, func(t *testing.T) {
			checkInvalidTransform(t, source, m.Name, kind == types.None)
		})
	}
}

func checkInvalidTransform(t *testing.T, source, name string, inactive bool) {
	t.Helper()
	// Only construct the receiver with checked source. Pass the non-callable
	// directly to both runtime paths, bypassing the shared static checks.
	r := engine.NewSession(engine.Options{Typed: true}).Execute("receiver.mk", source)
	if len(r.Diagnostics) != 0 || r.Value == nil {
		t.Fatal(r.Diagnostics)
	}
	env := object.NewEnvironment()
	env.Set("receiver", r.Value)
	p := parser.New(lexer.New("receiver." + name + "(1)"))
	program := p.ParseProgram()
	if len(p.Diagnostics()) != 0 {
		t.Fatal(p.Diagnostics())
	}
	interpreted := evaluator.Eval(program, env)
	vm := machine{}
	compiled := vm.collectionResult(name, []object.Object{r.Value, &object.Integer{Value: 1}})
	if inactive {
		checkInactiveMap(t, r.Value, interpreted, compiled)
		return
	}
	checkCallbackRejection(t, interpreted, diagnostic.Runtime, "callback must be a function, got INTEGER")
	checkCallbackRejection(t, compiled, DiagnosticKind, "callback must be a function")
}

func checkCallbackRejection(t *testing.T, got object.Object, kind diagnostic.Kind, message string) {
	t.Helper()
	failure, ok := got.(*object.Error)
	if !ok {
		t.Fatalf("want error %s: %s, got %T: %+v", kind, message, got, got)
	}
	if failure.Kind != kind || failure.Message != message {
		t.Fatalf("want %s: %s, got %+v", kind, message, got)
	}
}

func checkInactiveMap(t *testing.T, receiver, interpreted, compiled object.Object) {
	t.Helper()
	if interpreted != receiver || compiled != receiver {
		t.Fatalf("inactive map must return original receiver: %v, %v", interpreted, compiled)
	}
}
