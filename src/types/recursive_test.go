package types

import "testing"

func TestRecursiveNominalGroup(t *testing.T) {
	var g NominalGroup
	list, err := g.Reserve("List", Enum)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.DefineEnum(list, []Variant{{Name: "Nil"}, {Name: "Cons", Payload: []*Type{I64, list}}}); err != nil {
		t.Fatal(err)
	}
	if err = g.Seal(); err != nil {
		t.Fatal(err)
	}
	_, payload, ok := list.VariantIndex("Cons")
	if !ok || payload[1] != list || !Concrete(list) {
		t.Fatal("recursive identity lost")
	}
	var s Solver
	if s.Resolve(list) != list || len(FreeVariables(list)) != 0 || Substitute(list, nil) != list {
		t.Fatal("closed type traversal changed recursive identity")
	}
	if err = g.DefineEnum(list, []Variant{{Name: "Bad"}}); err == nil {
		t.Fatal("mutated sealed group")
	}
}
func TestRecursiveGroupFiniteValues(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kind    Kind
		build   func(*Type, *Type) ([]Field, []Variant)
		wantErr bool
	}{
		{"direct", Struct, func(a, b *Type) ([]Field, []Variant) { return []Field{{"next", a}}, nil }, true},
		{"option", Struct, func(a, b *Type) ([]Field, []Variant) { opt, _ := Apply(Option, a); return []Field{{"next", opt}}, nil }, false},
		{"array", Struct, func(a, b *Type) ([]Field, []Variant) { xs, _ := Apply(Array, a); return []Field{{"children", xs}}, nil }, false},
		{"empty matrix", Struct, func(a, b *Type) ([]Field, []Variant) { m, _ := Apply(Matrix, a); return []Field{{"matrix", m}}, nil }, false},
		{"mutual mandatory", Struct, func(a, b *Type) ([]Field, []Variant) { return []Field{{"next", b}}, nil }, true},
		{"mutual option", Struct, func(a, b *Type) ([]Field, []Variant) { opt, _ := Apply(Option, b); return []Field{{"next", opt}}, nil }, false},
		{"enum base", Enum, func(a, b *Type) ([]Field, []Variant) {
			return nil, []Variant{{Name: "End"}, {Name: "Again", Payload: []*Type{a}}}
		}, false},
		{"enum mandatory", Enum, func(a, b *Type) ([]Field, []Variant) { return nil, []Variant{{Name: "Again", Payload: []*Type{a}}} }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var g NominalGroup
			a, err := g.Reserve("A", tc.kind)
			if err != nil {
				t.Fatal(err)
			}
			b, err := g.Reserve("B", Struct)
			if err != nil {
				t.Fatal(err)
			}
			fields, variants := tc.build(a, b)
			if tc.kind == Struct {
				err = g.DefineStruct(a, fields)
			} else {
				err = g.DefineEnum(a, variants)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = g.DefineStruct(b, []Field{{"a", a}}); err != nil {
				t.Fatal(err)
			}
			if err = g.Seal(); (err != nil) != tc.wantErr {
				t.Fatalf("seal: %v", err)
			}
		})
	}
}
