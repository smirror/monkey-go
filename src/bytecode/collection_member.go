package bytecode

type MemberSpec struct{
	Name string
	Arity uint32 // receiver included
}

var collectionMembers=[...]MemberSpec{
	{"iter",1},{"take",2},{"collect",1},{"entries",1},
	{"keys",1},{"values",1},{"len",1},{"get",2},{"map",2},{"filter",2},{"push",2},
	{"isSome",1},{"unwrapOr",2},{"isOk",1},{"errorValue",1},{"next",1},{"close",1},
}

func CollectionMemberSpec(operand uint32)(MemberSpec,bool){
	if operand>=uint32(len(collectionMembers)){return MemberSpec{},false}
	return collectionMembers[operand],true
}

func CollectionMemberOperand(name string)(uint32,MemberSpec,bool){
	for i,spec:=range collectionMembers {
		if spec.Name==name {return uint32(i),spec,true}
	}
	return 0,MemberSpec{},false
}
