package object

import (
	"monkey-go/src/types"
	"testing"
)

func TestAssociatedRegistryTransaction(t *testing.T){
	env:=NewEnvironment()
	owner,err:=types.NewDefined("ID",types.I64);if err!=nil{t.Fatal(err)}
	finish:=env.BeginNominalMethodTransaction()
	if !env.RegisterAssociated(owner,"DEFAULT",&Integer{Value:42}){t.Fatal("register")}
	if _,ok:=env.LookupAssociated(owner,"DEFAULT");!ok{t.Fatal("pending value missing")}
	finish(false)
	if _,ok:=env.LookupAssociated(owner,"DEFAULT");ok{t.Fatal("failed module published member")}
	finish=env.BeginNominalMethodTransaction()
	if !env.RegisterAssociated(owner,"DEFAULT",&Integer{Value:43}){t.Fatal("retry")}
	finish(true)
	if v,ok:=env.LookupAssociated(owner,"DEFAULT");!ok||v.Inspect()!="43"{t.Fatal("commit")}
}
