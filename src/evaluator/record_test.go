package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"testing"
)

func TestUncheckedRecordDiagnostics(t *testing.T) {
	checkOperatorError(t, "struct P{x:i64}", "type declarations require static checking")
	checkOperatorError(t, "P{x:42}", "record construction requires static checking")
	checkOperatorError(t, "1.x", "field access requires RECORD, got INTEGER")
}

func TestRecordEvaluatorCheckedLayoutBoundaries(t *testing.T) {
	layout, _ := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	env := object.NewEnvironment()
	node := &ast.RecordLiteral{Layout: layout, Fields: []ast.RecordField{{Name: token.Token{Literal: "y"}, Value: &ast.IntegerLiteral{Value: 1}}}}
	assertRecordError(t, evalRecordLiteral(node, env), "invalid checked field: y")
	node.Fields = nil
	assertRecordError(t, evalRecordLiteral(node, env), "invalid checked record layout")
	node.Fields = []ast.RecordField{{Name: token.Token{Literal: "x"}, Value: &ast.IntegerLiteral{Value: 42}}}
	record := evalRecordLiteral(node, env)
	env.Set("p", record)
	testIntegerObject(t, evalOperatorInputWithRecord(t, env, "p.x"), 42)
	assertRecordError(t, evalOperatorInputWithRecord(t, env, "p.y"), "unknown field y")
}

func assertRecordError(t *testing.T, value object.Object, want string) {
	t.Helper()
	failure, ok := value.(*object.Error)
	if !ok {
		t.Fatalf("missing diagnostic: %v", value)
	}
	if failure.Message != want {
		t.Fatal(failure.Message)
	}
}

func evalOperatorInputWithRecord(t *testing.T, env *object.Environment, source string) object.Object {
	t.Helper()
	p := expandMacroProgram(t, source, object.NewEnvironment())
	return Eval(p, env)
}

func TestFieldUpdateHostRecord(t *testing.T) {
	layout, _ := types.NewStruct("P", []types.Field{{Name: "x", Type: types.I64}})
	p, ok := object.NewRecord(layout, []object.Object{&object.Integer{Value: 1}})
	if !ok {
		t.Fatal("record construction failed")
	}
	env := object.NewEnvironment()
	env.Set("p", p)
	testIntegerObject(t, evalOperatorInputWithRecord(t, env, "p.x+=41"), 42)
	testIntegerObject(t, evalOperatorInputWithRecord(t, env, "p.x"), 42)
	if p.Inspect() != "P {x: 1}" {
		t.Fatal("original record mutated")
	}
	assertRecordError(t, evalOperatorInputWithRecord(t, env, "p.y=1"), "unknown field y")
	assertRecordError(t, evalOperatorInputWithRecord(t, env, "p.x.y=1"), "field update requires RECORD, got INTEGER")
	assertRecordError(t, evalOperatorInputWithRecord(t, env, "p.x/=0"), "division by zero")
	testIntegerObject(t, evalOperatorInputWithRecord(t, env, "p.x"), 42)
}
