package object

import (
	"monkey-go/src/types"
	"testing"
)

func TestAssociatedRegistryTransaction(t *testing.T) {
	env := NewEnvironment()
	owner, err := types.NewDefined("ID", types.I64)
	if err != nil {
		t.Fatal(err)
	}
	id := owner.NominalIdentity()
	finish := env.BeginNominalMethodTransaction()
	if !env.RegisterAssociated(id, "DEFAULT", &Integer{Value: 42}) {
		t.Fatal("register")
	}
	if _, ok := env.LookupAssociated(id, "DEFAULT"); !ok {
		t.Fatal("pending value missing")
	}
	finish(false)
	if _, ok := env.LookupAssociated(id, "DEFAULT"); ok {
		t.Fatal("failed module published member")
	}
	finish = env.BeginNominalMethodTransaction()
	if !env.RegisterAssociated(id, "DEFAULT", &Integer{Value: 43}) {
		t.Fatal("retry")
	}
	finish(true)
	if v, ok := env.LookupAssociated(id, "DEFAULT"); !ok || v.Inspect() != "43" {
		t.Fatal("commit")
	}
}
