package types

import "testing"

func TestNestedReceiverPatternMatching(t *testing.T){
	v,w:=FreshVariable(),FreshVariable()
	box,err:=NewGenericStruct("Box",[]*Type{v},[]Field{{Name:"value",Type:v}})
	if err!=nil{t.Fatal(err)}
	wrap:=func(k Kind,x *Type)*Type{
		inner,err:=Apply(k,x);if err!=nil{t.Fatal(err)}
		outer,err:=box.Apply(inner);if err!=nil{t.Fatal(err)}
		return outer
	}
	array:=wrap(Array,v)
	option:=wrap(Option,w)
	concrete:=wrap(Array,I64)
	if ReceiverTemplatesOverlap(array,option){t.Fatal("different constructors overlap")}
	if !ReceiverTemplatesOverlap(array,concrete){t.Fatal("closed instance not covered")}
	if MethodReceiverKey(array)!=MethodReceiverKey(wrap(Array,w)){t.Fatal("binder spelling changed key")}
	if MethodReceiverKey(array)==MethodReceiverKey(option){t.Fatal("different patterns have same key")}
	sub,ok:=ReceiverArguments(array,concrete)
	if !ok||!Equal(sub[v.ID()],I64){t.Fatal("nested substitution lost",sub)}
	if _,ok:=ReceiverArguments(array,option);ok{t.Fatal("mismatched constructor accepted")}
	rigid,err:=box.Apply(w);if err!=nil{t.Fatal(err)}
	if _,ok:=ReceiverArguments(array,rigid);ok{t.Fatal("assumed constructor for a rigid variable")}
	if !ReceiverTemplatesOverlap(array,rigid){t.Fatal("wildcard should overlap nested pattern")}
}
