package object

import (
	"monkey-go/src/ast"
	"testing"
)

func TestImmutableBindingCannotBeUpdatedThroughHostAPI(t *testing.T) {
	env := NewEnvironment()
	name := ast.Symbol{Name: "fixed"}
	one, two := &Integer{Value: 1}, &Integer{Value: 2}
	env.DeclareSymbol(name, one, false)
	binding, ok := env.ResolveBinding(name)
	if !ok || binding.Mutable() {
		t.Fatal("expected immutable binding")
	}
	if binding.Set(two) != nil {
		t.Fatal("immutable cell accepted a write")
	}
	if _, ok := env.ReassignSymbol(name, two); ok {
		t.Fatal("immutable symbol accepted a write")
	}
	if _, ok := env.Reassign("fixed", two); ok {
		t.Fatal("immutable name accepted a write")
	}
	assertEnvironmentBinding(t, env, name, one)
	env.SetSymbol(name, two)
	assertEnvironmentBinding(t, env, name, two)
	if binding.Value() != one {
		t.Fatal("fresh declaration overwrote immutable cell")
	}
}

func TestCaptureSharesCellsButNotDeclarations(t *testing.T) {
	root := NewEnvironment()
	child := NewEnclosedEnvironment(root)
	name := ast.Symbol{Name: "value"}
	one, two, three := &Integer{Value: 1}, &Integer{Value: 2}, &Integer{Value: 3}
	root.DeclareSymbol(name, one, true)
	captured := child.Capture()
	root.ReassignSymbol(name, two)
	assertEnvironmentBinding(t, captured, name, two)
	root.DeclareSymbol(name, three, false)
	assertEnvironmentBinding(t, captured, name, two)
	assertEnvironmentBinding(t, child, name, three)
	captured.ReassignSymbol(name, one)
	assertEnvironmentBinding(t, captured, name, one)
	assertEnvironmentBinding(t, root, name, three)
	newName := ast.Symbol{Name: "new"}
	child.SetSymbol(newName, one)
	assertEnvironmentMissing(t, captured, newName)
	captured.SetSymbol(name, two)
	assertEnvironmentBinding(t, captured, name, two)
	assertEnvironmentBinding(t, root, name, three)
}

func TestMacroCaptureKeepsHygienicCells(t *testing.T) {
	root := NewEnvironment()
	origin := ast.NewSyntaxContext()
	env := NewMacroEnvironment(root, origin)
	name := ast.Symbol{Name: "state", Context: origin}
	one, two := &Integer{Value: 1}, &Integer{Value: 2}
	root.Set("state", two)
	env.DeclareSymbol(name, one, false)
	captured := env.Capture()
	env.DeclareSymbol(name, two, true)
	assertEnvironmentBinding(t, captured, name, one)
	assertEnvironmentBinding(t, env, name, two)
	if _, ok := captured.ReassignSymbol(name, two); ok {
		t.Fatal("captured immutable hygienic name accepted write")
	}
}

func TestFunctionCaptureSelectsSharedLocalCells(t *testing.T) {
	root := NewEnvironment()
	outer := NewEnclosedEnvironment(root)
	inner := NewEnclosedEnvironment(outer)
	x, y, unused := ast.Symbol{Name: "x"}, ast.Symbol{Name: "y"}, ast.Symbol{Name: "payload"}
	one, two, three := &Integer{Value: 1}, &Integer{Value: 2}, &Integer{Value: 3}
	root.Set("global", one)
	outer.SetSymbol(x, one)
	outer.SetSymbol(y, two)
	inner.SetSymbol(x, two)
	inner.SetSymbol(unused, three)
	captured := inner.CaptureFunction([]ast.Symbol{x, y})
	assertEnvironmentMissing(t, captured, unused)
	assertEnvironmentBinding(t, captured, x, two)
	assertEnvironmentBinding(t, captured, y, two)
	inner.Reassign("x", three)
	inner.Set("x", one)
	root.Set("global", three)
	assertEnvironmentBinding(t, captured, x, three)
	assertEnvironmentBinding(t, captured, ast.Symbol{Name: "global"}, one)
	captured.Reassign("y", one)
	assertEnvironmentBinding(t, outer, y, one)
	captured.Set("x", two)
	assertEnvironmentBinding(t, inner, x, one)
}

func TestFunctionCaptureSelectionAndFallback(t *testing.T) {
	root := NewEnvironment()
	e := NewEnclosedEnvironment(root)
	x := ast.Symbol{Name: "x"}
	one, two := &Integer{Value: 1}, &Integer{Value: 2}
	e.Set("x", one)
	whole := e.CaptureFunction([]ast.Symbol{x})
	none := e.CaptureFunction([]ast.Symbol{})
	dynamic := e.CaptureFunction(nil)
	e.Set("x", two)
	assertEnvironmentBinding(t, whole, x, one)
	assertEnvironmentBinding(t, dynamic, x, one)
	assertEnvironmentMissing(t, none, x)
	whole.Set("x", two)
	assertEnvironmentBinding(t, dynamic, x, one)
}
