package types

import (
	"strconv"
	"strings"
)

// MethodReceiverKey canonicalizes direct binders as wildcards. Bounds do
// not distinguish patterns: potentially overlapping patterns are rejected.
func MethodReceiverKey(receiver *Type)ID{
	if Concrete(receiver)||receiver.NominalIdentity()==""{return receiver.ID()}
	var key strings.Builder
	key.WriteString(string(receiver.NominalIdentity()))
	key.WriteString("<pattern:")
	for _,arg:=range receiver.Arguments(){
		if arg.Kind()==Variable{key.WriteString("*;");continue}
		id:=string(arg.ID())
		key.WriteString(strconv.Itoa(len(id)));key.WriteByte(':');key.WriteString(id);key.WriteByte(';')
	}
	key.WriteByte('>')
	return ID(key.String())
}

// Two patterns are disjoint only when a position fixes different closed
// arguments. Bounds alone never prove disjointness; no ordering or
// most-specific fallback is introduced.
func ReceiverTemplatesOverlap(a,b *Type)bool{
	if Equal(a,b){return true}
	if a.NominalIdentity()==""||a.NominalIdentity()!=b.NominalIdentity(){return false}
	if Concrete(a)&&Concrete(b){return false}
	aa,bb:=a.Arguments(),b.Arguments()
	if len(aa)!=len(bb){return false}
	for i,x:=range aa{
		if Concrete(x)&&Concrete(bb[i])&&!Equal(x,bb[i]){return false}
	}
	return true
}

// ReceiverArguments maps the direct receiver binders to the concrete or
// enclosing rigid application. A closed receiver requires exact identity.
func ReceiverArguments(template,actual *Type)(map[ID]*Type,bool){
	out:=make(map[ID]*Type)
	if Concrete(template){return out,Equal(template,actual)}
	if template.NominalIdentity()==""||template.NominalIdentity()!=actual.NominalIdentity(){return nil,false}
	a,b:=template.Arguments(),actual.Arguments()
	if len(a)!=len(b){return nil,false}
	for i,v:=range a{
		if v.Kind()==Variable {
			if out[v.ID()]!=nil{return nil,false}
			out[v.ID()]=b[i]
		}else if !Concrete(v)||!Equal(v,b[i]){return nil,false}
	}
	return out,true
}

// MethodReceiver returns the full template's first value parameter.
func MethodReceiver(fn *Type)*Type{
	if fn.Kind()==Quantified{fn=fn.Arguments()[0]}
	if fn.Kind()!=Function||len(fn.params)==0{return nil}
	return fn.params[0].Type
}

// BindReceiverOnly specializes all receiver binders. Interface requirements
// are closed monomorphic signatures, so method-specific binders cannot
// remain when using a method as an implementation witness.
func BindReceiverOnly(fn,receiver *Type)*Type{
	if fn.Kind()!=Quantified{return fn}
	body:=fn.args[0]
	sub,ok:=ReceiverArguments(MethodReceiver(fn),receiver)
	if !ok||len(sub)!=len(fn.bound){return nil}
	for _,v:=range fn.bound{if sub[v.ID()]==nil{return nil}}
	return Substitute(body,sub)
}

// ReceiverCondition is a substituted premise of a receiver template.
type ReceiverCondition struct{
	Argument *Type
	Contract *Interface
}

// ReceiverConditions does not prove a bound; it instantiates the declared
// premises. The checker proves them against its visible explicit impls.
// Closed receiver declarations have no receiver variables.
func ReceiverConditions(template,actual *Type)([]ReceiverCondition,bool){
	if template==nil||actual==nil{return nil,false}
	sub,ok:=ReceiverArguments(template,actual)
	if !ok{return nil,false}
	if Concrete(template){return nil,true}
	var out []ReceiverCondition
	for _,v:=range template.args{
		if bound:=v.Constraint();bound!=nil{
			out=append(out,ReceiverCondition{Argument:sub[v.ID()],Contract:bound})
		}
	}
	return out,true
}

// ReceiverConditionsCompatible checks the declared bounds of an open
// exported impl witness. Concrete premises have already been checked by
// its defining module; a rigid variable cannot promise a stronger bound
// than the exported impl's own condition.
func ReceiverConditionsCompatible(template,actual *Type)bool{
	conditions,ok:=ReceiverConditions(template,actual)
	if !ok{return false}
	for _,condition:=range conditions{
		if condition.Argument.Kind()==Variable&&!condition.Argument.Constraint().Includes(condition.Contract){return false}
	}
	return true
}
