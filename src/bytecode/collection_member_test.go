package bytecode

import "testing"

func TestCollectionMemberTable(t *testing.T){
	for i,spec:=range collectionMembers {
		operand,actual,ok:=CollectionMemberOperand(spec.Name)
		if !ok||operand!=uint32(i)||actual!=spec {t.Fatal(spec)}
		if read,ok:=CollectionMemberSpec(operand);!ok||read!=spec {t.Fatal(read)}
	}
	if _,ok:=CollectionMemberSpec(99);ok {t.Fatal("unknown operand accepted")}
	if _,_,ok:=CollectionMemberOperand("import");ok {t.Fatal("host capability exposed")}
}
