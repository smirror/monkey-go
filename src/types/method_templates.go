package types

// MethodReceiverKey uses the nominal family for a fully generic receiver
// template and the exact application for a closed receiver.
func MethodReceiverKey(receiver *Type)ID{
	if !Concrete(receiver)&&receiver.NominalIdentity()!=""{return receiver.NominalIdentity()}
	return receiver.ID()
}

// ReceiverTemplatesOverlap deliberately reserves one open template per
// nominal family/name (or contract), even for partial templates. This
// conservative rule avoids unordered competing candidates in the registry.
func ReceiverTemplatesOverlap(a,b *Type)bool{
	return Equal(a,b)||a.NominalIdentity()!=""&&a.NominalIdentity()==b.NominalIdentity()&&(!Concrete(a)||!Concrete(b))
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
