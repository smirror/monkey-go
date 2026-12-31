package types

import "testing"

type mixedGroupFixture struct {
	closed  NominalGroup
	generic GenericNominalGroup
	root    *Type
	branch  *Nominal
	param   *Type
}

func newMixedGroupFixture(t *testing.T) *mixedGroupFixture {
	t.Helper()
	f := &mixedGroupFixture{param: FreshVariable()}
	var err error
	f.root, err = f.closed.Reserve("Root", Struct)
	if err != nil {
		t.Fatal(err)
	}
	f.branch, err = f.generic.Reserve("Branch", Struct, []*Type{f.param})
	if err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *mixedGroupFixture) define(t *testing.T, rootFields, branchFields []Field) {
	t.Helper()
	if err := f.closed.DefineStruct(f.root, rootFields); err != nil {
		t.Fatal(err)
	}
	if err := f.generic.DefineStruct(f.branch, branchFields); err != nil {
		t.Fatal(err)
	}
}
func (f *mixedGroupFixture) seal() error { return SealNominalGroups(&f.closed, &f.generic) }

func TestMixedNominalGroupIdentity(t *testing.T) {
	f := newMixedGroupFixture(t)
	child, _ := f.branch.Apply(I64)
	next, _ := Apply(Option, f.root)
	f.define(t, []Field{{"child", child}}, []Field{{"value", f.param}, {"parent", next}})
	if err := f.seal(); err != nil {
		t.Fatal(err)
	}
	_, layout, ok := f.root.FieldIndex("child")
	if !ok || !Equal(layout, child) {
		t.Fatal("fixed generic instance lost")
	}
	_, parent, ok := layout.FieldIndex("parent")
	if !ok || parent.Arguments()[0] != f.root {
		t.Fatal("closed nominal identity lost")
	}
	_, value, ok := layout.FieldIndex("value")
	if !ok || !Equal(value, I64) {
		t.Fatal("generic substitution lost")
	}
}
func TestMixedGroupRejectsUninhabitedCycles(t *testing.T) {
	f := newMixedGroupFixture(t)
	child, _ := f.branch.Apply(I64)
	f.define(t, []Field{{"child", child}}, []Field{{"parent", f.root}})
	if err := f.seal(); err == nil {
		t.Fatal("mandatory mixed cycle accepted")
	}
}
func TestMixedGroupChecksConcreteNeverApplication(t *testing.T) {
	f := newMixedGroupFixture(t)
	child, _ := f.branch.Apply(NeverType)
	parent, _ := Apply(Option, f.root)
	f.define(t, []Field{{"child", child}}, []Field{{"value", f.param}, {"parent", parent}})
	if err := f.seal(); err == nil {
		t.Fatal("uninhabited concrete recursive root accepted")
	}
}
func TestMixedGroupRejectsGrowingArgumentsBeforeExpansion(t *testing.T) {
	f := newMixedGroupFixture(t)
	a, _ := f.branch.Apply(I64)
	array, _ := Apply(Array, f.param)
	growing, _ := f.branch.Apply(array)
	opt, _ := Apply(Option, growing)
	f.define(t, []Field{{"child", a}}, []Field{{"parent", f.root}, {"next", opt}})
	if err := f.seal(); err == nil {
		t.Fatal("growing cycle accepted")
	}
	if f.branch.ready {
		t.Fatal("invalid family became ready")
	}
}
func TestMixedGroupIncompleteReservations(t *testing.T) {
	f := newMixedGroupFixture(t)
	if err := f.seal(); err == nil {
		t.Fatal("incomplete group accepted")
	}
	f = newMixedGroupFixture(t)
	if err := f.closed.DefineStruct(f.root, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.seal(); err == nil {
		t.Fatal("incomplete generic group accepted")
	}
}
func TestMixedGroupAllowsResetAcrossClosedCycle(t *testing.T) {
	f := newMixedGroupFixture(t)
	u := FreshVariable()
	other, _ := f.generic.Reserve("Other", Struct, []*Type{u})
	array, _ := Apply(Array, f.param)
	next, _ := other.Apply(array)
	rootChild, _ := f.branch.Apply(I64)
	parent, _ := Apply(Option, f.root)
	f.define(t, []Field{{"child", rootChild}}, []Field{{"next", next}})
	if err := f.generic.DefineStruct(other, []Field{{"parent", parent}}); err != nil {
		t.Fatal(err)
	}
	if err := f.seal(); err != nil {
		t.Fatal("closed cycle resets arguments", err)
	}
	if !f.branch.ready || !other.ready {
		t.Fatal("finite families not published")
	}
}
