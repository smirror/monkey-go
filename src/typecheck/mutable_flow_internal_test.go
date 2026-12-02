package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"testing"
)

func TestRefinableMutableBindingClassification(t *testing.T) {
	analysis := &semantic.Analysis{Frames: map[semantic.FrameID]*semantic.Frame{
		2: {Captures: map[semantic.BindingID]semantic.Capture{7: {Binding: 7, ByCell: true}}},
	}}
	c := checker{result: &Result{Analysis: analysis}}
	for _, tc := range []struct {
		name    string
		binding semantic.Binding
		want    bool
	}{
		{"immutable", semantic.Binding{Kind: semantic.GlobalBinding}, true},
		{"local", semantic.Binding{Kind: semantic.LocalBinding, Mutable: true}, true},
		{"parameter", semantic.Binding{Kind: semantic.ParameterBinding, Mutable: true}, true},
		{"iteration", semantic.Binding{Kind: semantic.IterationBinding, Mutable: true}, true},
		{"global", semantic.Binding{Kind: semantic.GlobalBinding, Mutable: true}, false},
		{"captured", semantic.Binding{ID: 7, Kind: semantic.LocalBinding, Mutable: true}, false},
		{"by-name", semantic.Binding{Kind: semantic.ParameterBinding, Mutable: true, ByName: true}, false},
		{"recursive", semantic.Binding{Kind: semantic.LocalBinding, Mutable: true, Recursive: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.refinableBinding(tc.binding); got != tc.want {
				t.Fatalf("refinable = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMutableFactsAreDiscardedWithoutChangingInput(t *testing.T) {
	c := checker{result: &Result{Analysis: &semantic.Analysis{Bindings: map[semantic.BindingID]semantic.Binding{
		1: {Mutable: true}, 2: {},
	}}}}
	base := flowFacts{1: types.I64, 2: types.Text}
	got := c.withoutMutableFacts(base)
	if got[1] != nil {
		t.Fatal("mutable fact survived")
	}
	if !types.Equal(got[2], types.Text) {
		t.Fatal("immutable fact was lost")
	}
	if !types.Equal(base[1], types.I64) {
		t.Fatal("original fact map was changed")
	}
}

func TestConditionWriteInvalidatesOnlyResolvedWrites(t *testing.T) {
	read, write, compound, unresolved := &ast.Identifier{}, &ast.Identifier{}, &ast.Identifier{}, &ast.Identifier{}
	c := checker{result: &Result{Analysis: &semantic.Analysis{References: map[*ast.Identifier]semantic.Reference{
		read: {Binding: 1, Use: semantic.Read}, write: {Binding: 2, Use: semantic.Write}, compound: {Binding: 3, Use: semantic.ReadWrite},
	}}}}
	base := flowFacts{1: types.I64, 2: types.I64, 3: types.Text, 4: types.Bool}
	node := &ast.ArrayLiteral{Elements: []ast.Expression{read, write, compound, unresolved}}
	got := c.withoutConditionWrites(node, base)
	if len(got) != 2 {
		t.Fatalf("wrong remaining facts: %v", got)
	}
	if !types.Equal(got[1], types.I64) || !types.Equal(got[4], types.Bool) {
		t.Fatal("unwritten facts were lost")
	}
	if len(base) != 4 {
		t.Fatal("original facts were modified")
	}
}
