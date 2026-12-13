package types

import (
	"fmt"
	"slices"
	"strings"
)

// IntersectInterfaces describes conjunction of already declared nominal
// contracts, not a new implementable interface. The identity is independent
// of bound order and repeated contracts. Conflicting method signatures are
// rejected because a receiver has one method per name.
func IntersectInterfaces(contracts ...*Interface)(*Interface,error){
	byID:=make(map[ID]*Interface)
	for _,contract:=range contracts{
		if contract==nil{return nil,fmt.Errorf("invalid interface bound")}
		for _,part:=range contract.Components(){byID[part.ID()]=part}
	}
	ids:=make([]ID,0,len(byID))
	for id:=range byID{ids=append(ids,id)}
	slices.Sort(ids)
	if len(ids)==0{return nil,fmt.Errorf("empty interface bound")}
	if len(ids)==1{return byID[ids[0]],nil}
	out:=&Interface{}
	methods:=make(map[string]*Type)
	var names,identity []string
	for _,id:=range ids{
		part:=byID[id]
		out.components=append(out.components,part)
		names=append(names,part.Name())
		identity=append(identity,fmt.Sprintf("%d:%s",len(id),id))
		for _,m:=range part.Methods(){
			if prior:=methods[m.Name];prior!=nil&&!Equal(prior,m.Signature){
				return nil,fmt.Errorf("conflicting interface bounds for method %s",m.Name)
			}
			methods[m.Name]=m.Signature
		}
	}
	for name,sig:=range methods{out.methods=append(out.methods,Requirement{Name:name,Signature:sig})}
	slices.SortFunc(out.methods,func(a,b Requirement)int{return strings.Compare(a.Name,b.Name)})
	out.name=strings.Join(names," + ")
	out.id=ID("intersection["+strings.Join(identity,"")+"]")
	return out,nil
}
