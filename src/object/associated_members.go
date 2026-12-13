package object

import "monkey-go/src/types"

// RegisterAssociated records only an executed declaration. This registry
// shares the same transaction boundary as checked nominal methods.
func(e *Environment) RegisterAssociated(owner *types.Type,name string,value Object)bool{
	if owner==nil||owner.NominalIdentity()==""||!types.Concrete(owner)||name==""||value==nil||e.methods==nil{return false}
	if _,exists:=e.LookupAssociated(owner,name);exists{return false}
	target:=e.methods.associated
	if n:=len(e.methods.pendingAssociated);n!=0{target=e.methods.pendingAssociated[n-1]}
	target[methodIdentity{owner.ID(),name}]=value
	return true
}
func(e *Environment) LookupAssociated(owner *types.Type,name string)(Object,bool){
	if owner==nil||e.methods==nil{return nil,false}
	key:=methodIdentity{owner.ID(),name}
	for i:=len(e.methods.pendingAssociated)-1;i>=0;i--{
		if v,ok:=e.methods.pendingAssociated[i][key];ok{return v,true}
	}
	v,ok:=e.methods.associated[key]
	return v,ok
}
