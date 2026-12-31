package types

import (
	"strings"
	"testing"
)

func TestRecursiveParameterFlowGrowth(t *testing.T) {
	for _, tc := range []struct {
		name   string
		edges  parameterFlows
		reject bool
	}{
		{"permutation", parameterFlows{"a": {{target: "b"}}, "b": {{target: "a"}}}, false},
		{"reset", parameterFlows{"a": {{target: "b", growing: true}}}, false},
		{"growth", parameterFlows{"a": {{target: "b", growing: true}}, "b": {{target: "a"}}}, true},
		{"self growth", parameterFlows{"a": {{target: "a", growing: true}}}, true},
		{"unrelated cycle", parameterFlows{"a": {{target: "b", growing: true}}, "b": {{target: "b"}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.edges.validate(); (err != nil) != tc.reject {
				t.Fatal(err)
			}
		})
	}
}

func TestRecursiveLayoutBudget(t *testing.T) {
	var group GenericNominalGroup
	params := make([]*Type, 8)
	for i := range params {
		params[i] = FreshVariable()
	}
	n, err := group.Reserve("Permutation", Struct, params)
	if err != nil {
		t.Fatal(err)
	}
	swap := append([]*Type(nil), params...)
	swap[0], swap[1] = swap[1], swap[0]
	rotate := append(append([]*Type(nil), params[1:]...), params[0])
	a, _ := n.Apply(swap...)
	b, _ := n.Apply(rotate...)
	x, _ := Apply(Option, a)
	y, _ := Apply(Option, b)
	if err := group.DefineStruct(n, []Field{{"swap", x}, {"rotate", y}}); err != nil {
		t.Fatal(err)
	}
	if err := group.Seal(); err == nil || !strings.Contains(err.Error(), "validation limit") {
		t.Fatal("factorial specialization graph escaped budget", err)
	}
}
func TestRecursiveParameterForeignBinder(t *testing.T) {
	p, q := FreshVariable(), FreshVariable()
	source := &Nominal{name: "A", parameters: []*Type{p}}
	target := &Nominal{name: "B", parameters: []*Type{q}}
	f := make(parameterFlows)
	if err := f.addApplication(source, target, []*Type{FreshVariable()}); err == nil {
		t.Fatal("unrelated binder accepted")
	}
}
