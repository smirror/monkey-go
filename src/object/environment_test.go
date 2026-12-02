package object

import (
	"monkey-go/src/ast"
	"testing"
)

func TestOrdinaryEnvironmentBindings(t *testing.T) {
	root := NewEnvironment()
	child := NewEnclosedEnvironment(root)
	first := &Integer{Value: 1}
	second := &Integer{Value: 2}
	root.Set("value", first)
	if value, ok := child.Get("value"); !ok || value != first {
		t.Fatalf("child did not inherit an ordinary binding: %v, %v", value, ok)
	}
	if value, ok := child.Reassign("value", second); !ok || value != second {
		t.Fatalf("reassignment did not find the outer binding: %v, %v", value, ok)
	}
	assertEnvironmentBinding(t, root, ast.Symbol{Name: "value"}, second)
	child.Set("value", first)
	assertEnvironmentBinding(t, child, ast.Symbol{Name: "value"}, first)
	assertEnvironmentBinding(t, root, ast.Symbol{Name: "value"}, second)
	if _, ok := child.Reassign("missing", first); ok {
		t.Fatal("reassignment created an undeclared binding")
	}
	assertEnvironmentMissing(t, child, ast.Symbol{Name: "missing"})
}

func TestMacroEnvironmentsSeparateSyntaxOrigins(t *testing.T) {
	root := NewEnvironment()
	caller := NewEnclosedEnvironment(root)
	callerValue := &Integer{Value: 7}
	caller.Set("value", callerValue)
	firstContext := ast.NewSyntaxContext()
	secondContext := ast.NewSyntaxContext()
	first := NewMacroEnvironment(caller, firstContext)
	second := NewMacroEnvironment(first, secondContext)
	firstName := ast.Symbol{Name: "value", Context: firstContext}
	secondName := ast.Symbol{Name: "value", Context: secondContext}
	firstValue := &Integer{Value: 10}
	secondValue := &Integer{Value: 20}
	first.SetSymbol(firstName, firstValue)
	second.SetSymbol(secondName, secondValue)
	assertEnvironmentBinding(t, second, firstName, firstValue)
	assertEnvironmentBinding(t, second, secondName, secondValue)
	assertEnvironmentBinding(t, second, ast.Symbol{Name: "value"}, callerValue)
	assertEnvironmentMissing(t, first, secondName)
	assertEnvironmentMissing(t, root, ast.Symbol{Name: "value"})
}

func TestTemplateFreeNamesResolveAtTopLevel(t *testing.T) {
	root := NewEnvironment()
	caller := NewEnclosedEnvironment(root)
	context := ast.NewSyntaxContext()
	template := NewMacroEnvironment(caller, context)
	name := ast.Symbol{Name: "helper", Context: context}
	globalValue := &Integer{Value: 1}
	callerValue := &Integer{Value: 2}
	root.Set("helper", globalValue)
	caller.Set("helper", callerValue)
	assertEnvironmentBinding(t, template, name, globalValue)
	replacement := &Integer{Value: 3}
	if _, ok := template.ReassignSymbol(name, replacement); !ok {
		t.Fatal("definition-site reassignment failed")
	}
	assertEnvironmentBinding(t, root, ast.Symbol{Name: "helper"}, replacement)
	assertEnvironmentBinding(t, caller, ast.Symbol{Name: "helper"}, callerValue)
	root.Set("helper", globalValue)
	assertEnvironmentBinding(t, template, name, globalValue)
	caller.Set("callerOnly", callerValue)
	missing := ast.Symbol{Name: "callerOnly", Context: context}
	assertEnvironmentMissing(t, template, missing)
	if _, ok := template.ReassignSymbol(missing, replacement); ok {
		t.Fatal("template assignment captured a caller-only binding")
	}
}

func TestTemplateBindingsTakeEffectWhenExecuted(t *testing.T) {
	root := NewEnvironment()
	globalValue := &Integer{Value: 1}
	root.Set("value", globalValue)
	context := ast.NewSyntaxContext()
	template := NewMacroEnvironment(root, context)
	name := ast.Symbol{Name: "value", Context: context}
	assertEnvironmentBinding(t, template, name, globalValue)
	localValue := &Integer{Value: 2}
	template.SetSymbol(name, localValue)
	assertEnvironmentBinding(t, template, name, localValue)
	replacement := &Integer{Value: 3}
	if _, ok := template.ReassignSymbol(name, replacement); !ok {
		t.Fatal("introduced local reassignment failed")
	}
	assertEnvironmentBinding(t, template, name, replacement)
	assertEnvironmentBinding(t, root, ast.Symbol{Name: "value"}, globalValue)
}

func TestMacroFramesDelegateArgumentDeclarations(t *testing.T) {
	root := NewEnvironment()
	caller := NewEnclosedEnvironment(root)
	outerContext := ast.NewSyntaxContext()
	innerContext := ast.NewSyntaxContext()
	outer := NewMacroEnvironment(caller, outerContext)
	inner := NewMacroEnvironment(outer, innerContext)
	value := &Integer{Value: 7}
	callerName := ast.Symbol{Name: "argument"}
	outerName := ast.Symbol{Name: "exported", Context: outerContext}
	inner.SetSymbol(callerName, value)
	inner.SetSymbol(outerName, value)
	assertEnvironmentBinding(t, caller, callerName, value)
	assertEnvironmentMissing(t, root, callerName)
	assertEnvironmentBinding(t, outer, outerName, value)
	assertEnvironmentMissing(t, caller, outerName)
}

func TestRegularFramesOwnBindingsOfEverySyntaxOrigin(t *testing.T) {
	context := ast.NewSyntaxContext()
	template := NewMacroEnvironment(NewEnvironment(), context)
	function := NewEnclosedEnvironment(template)
	value := &Integer{Value: 7}
	for _, origin := range []*ast.SyntaxContext{nil, context, ast.NewSyntaxContext()} {
		name := ast.Symbol{Name: "parameter", Context: origin}
		function.SetSymbol(name, value)
		assertEnvironmentBinding(t, function, name, value)
		assertEnvironmentMissing(t, template, name)
	}
}

func TestRepeatedMacroExecutionsKeepCapturedBindingsIndependent(t *testing.T) {
	root := NewEnvironment()
	context := ast.NewSyntaxContext()
	name := ast.Symbol{Name: "state", Context: context}
	first := NewMacroEnvironment(root, context)
	first.SetSymbol(name, &Integer{Value: 1})
	closure := NewEnclosedEnvironment(first)
	second := NewMacroEnvironment(root, context)
	assertEnvironmentMissing(t, second, name)
	secondValue := &Integer{Value: 2}
	second.SetSymbol(name, secondValue)
	updated := &Integer{Value: 3}
	if _, ok := closure.ReassignSymbol(name, updated); !ok {
		t.Fatal("closure lost its captured binding")
	}
	assertEnvironmentBinding(t, first, name, updated)
	assertEnvironmentBinding(t, second, name, secondValue)
	assertEnvironmentMissing(t, root, name)
}

func assertEnvironmentBinding(t *testing.T, env *Environment, name ast.Symbol, want Object) {
	t.Helper()
	value, ok := env.GetSymbol(name)
	if !ok {
		t.Fatalf("binding %q was not found", name.Name)
	}
	if value != want {
		t.Fatalf("binding %q = %v, want %v", name.Name, value, want)
	}
}

func assertEnvironmentMissing(t *testing.T, env *Environment, name ast.Symbol) {
	t.Helper()
	if value, ok := env.GetSymbol(name); ok {
		t.Fatalf("unexpected binding %q: %v", name.Name, value)
	}
}

func TestResolvedBindingKeepsOriginalSlot(t *testing.T) {
	root := NewEnvironment()
	child := NewEnclosedEnvironment(root)
	name := ast.Symbol{Name: "value"}
	first := &Integer{Value: 1}
	second := &Integer{Value: 2}
	third := &Integer{Value: 3}
	root.SetSymbol(name, first)
	binding, ok := child.ResolveBinding(name)
	if !ok {
		t.Fatal("missing outer binding")
	}
	if got := binding.Value(); got != first {
		t.Fatalf("binding value = %v", got)
	}
	child.SetSymbol(name, second)
	if got := binding.Set(third); got != third {
		t.Fatalf("stored value = %v", got)
	}
	assertEnvironmentBinding(t, root, name, third)
	assertEnvironmentBinding(t, child, name, second)
	if _, ok := child.ResolveBinding(ast.Symbol{Name: "missing"}); ok {
		t.Fatal("resolved missing symbol")
	}
}

func TestSessionBuiltinRegistryIsIndependent(t *testing.T) {
	first := &Builtin{}
	replacement := &Builtin{}
	registry := map[string]*Builtin{"custom": first}
	root := NewEnvironmentWithBuiltins(registry)
	child := NewEnclosedEnvironment(root)
	registry["custom"] = replacement
	for _, env := range []*Environment{root, child} {
		if got, ok := env.LookupBuiltin("custom"); !ok || got != first {
			t.Fatalf("builtin registry changed: %v, %v", got, ok)
		}
		if _, ok := env.Get("custom"); ok {
			t.Fatal("builtin registered as ordinary binding")
		}
	}
	if _, ok := NewEnvironment().LookupBuiltin("custom"); ok {
		t.Fatal("builtin leaked into another environment")
	}
}
