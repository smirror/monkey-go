package types

import "testing"

func TestNominalStructIdentityAndImmutableLayout(t *testing.T) {
	fields:=[]Field{{Name:"x",Type:I64}}
	first,err:=NewStruct("Point",fields)
	if err!=nil{t.Fatal(err)}
	second,err:=NewStruct("Point",fields)
	if err!=nil{t.Fatal(err)}
	if Equal(first,second) || Assignable(first,second){
		t.Fatal("distinct declarations are structurally interchangeable")
	}
	fields[0].Type=Text
	clone:=first.Fields()
	clone[0].Name="bad"
	index,typ,ok:=first.FieldIndex("x")
	if !ok || index!=0 || !Equal(typ,I64){
		t.Fatal("layout changed")
	}
	if first.StructName()!="Point" || !Concrete(first){
		t.Fatal("incorrect nominal descriptor")
	}
	var solver Solver
	if err:=solver.Unify(first,second);err==nil{
		t.Fatal("nominal types unified")
	}
	if !Equal(solver.Resolve(first),first){
		t.Fatal("solver changed identity")
	}
}

func TestStructDescriptorValidation(t *testing.T) {
	if _,err:=NewStruct("",nil);err==nil{t.Fatal("missing name accepted")}
	wide,_:=Numeric(Integer,32,true)
	for _,fields:=range [][]Field{
		{{Name:"",Type:I64}},
		{{Name:"x",Type:nil}},
		{{Name:"x",Type:FreshVariable()}},
		{{Name:"x",Type:wide}},
		{{Name:"x",Type:I64},{Name:"x",Type:Bool}},
	}{
		if _,err:=NewStruct("Bad",fields);err==nil{t.Fatal("invalid layout accepted")}
	}
	empty,err:=NewStruct("Empty",nil)
	if err!=nil{t.Fatal(err)}
	if _,_,ok:=empty.FieldIndex("missing");ok{t.Fatal("invented field")}
	if _,_,ok:=I64.FieldIndex("x");ok{t.Fatal("scalar has fields")}
	if I64.StructName()!="" || I64.Fields()!=nil{t.Fatal("scalar has nominal layout")}
}
