package types

import "testing"

func TestExportedAliasTemplate(t *testing.T){
	v:=FreshVariable()
	target,_:=Apply(Array,v)
	params:=[]*Type{v}
	alias,err:=NewAliasTemplate(params,target)
	if err!=nil{t.Fatal(err)}
	params[0]=I64
	alias.Parameters()[0]=Bool
	if !Equal(alias.Parameters()[0],v)||!Equal(alias.Target(),target){t.Fatal("alias metadata mutated")}
	ns,err:=NewModuleNamespaceWithTypes("lib",nil,map[string]ExportedType{"A":{Alias:alias}})
	if err!=nil{t.Fatal(err)}
	entry,ok:=ns.ExportedType("A")
	if !ok||entry.Alias!=alias{t.Fatal("missing alias export")}
	for _,invalid:=range []ExportedType{{Alias:alias,Closed:I64},{Alias:&AliasTemplate{}}}{
		if _,err:=NewModuleNamespaceWithTypes("bad",nil,map[string]ExportedType{"A":invalid});err==nil{t.Fatal("invalid alias export accepted")}
	}
	for _,params:=range [][]*Type{nil,{I64},{v,v},{FreshVariable()}}{
		if _,err:=NewAliasTemplate(params,target);err==nil{t.Fatal("invalid alias binder accepted")}
	}
}
