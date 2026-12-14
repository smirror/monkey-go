package types

import "testing"

func TestExportedAliasTemplate(t *testing.T) {
	v := FreshVariable()
	target, _ := Apply(Array, v)
	params := []*Type{v}
	alias, err := NewAliasTemplate(params, target)
	if err != nil {
		t.Fatal(err)
	}
	params[0] = I64
	alias.Parameters()[0] = Bool
	if !Equal(alias.Parameters()[0], v) {
		t.Fatal("alias parameters mutated")
	}
	if !Equal(alias.Target(), target) {
		t.Fatal("alias target mutated")
	}
	checkAliasNamespace(t, alias)
}

func checkAliasNamespace(t *testing.T, alias *AliasTemplate) {
	t.Helper()
	ns, err := NewModuleNamespaceWithTypes("lib", nil, map[string]ExportedType{"A": {Alias: alias}})
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := ns.ExportedType("A")
	if !ok {
		t.Fatal("missing alias export")
	}
	if entry.Alias != alias {
		t.Fatal("wrong alias export")
	}
}

func TestInvalidAliasExports(t *testing.T) {
	alias, err := NewAliasTemplate([]*Type{FreshVariable()}, I64)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []ExportedType{{Alias: alias, Closed: I64}, {Alias: &AliasTemplate{}}} {
		if _, err := NewModuleNamespaceWithTypes("bad", nil, map[string]ExportedType{"A": invalid}); err == nil {
			t.Fatal("invalid alias export accepted")
		}
	}
}

func TestInvalidAliasBinders(t *testing.T) {
	v := FreshVariable()
	target, _ := Apply(Array, v)
	for _, params := range [][]*Type{nil, {I64}, {v, v}, {FreshVariable()}, {nil}} {
		if _, err := NewAliasTemplate(params, target); err == nil {
			t.Fatal("invalid alias binder accepted")
		}
	}
}
