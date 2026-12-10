package types

// MethodReceiverKey uses the nominal family for a fully generic receiver
// template and the exact application for a closed receiver.
func MethodReceiverKey(receiver *Type)ID{
	if !Concrete(receiver)&&receiver.NominalIdentity()!=""{return receiver.NominalIdentity()}
	return receiver.ID()
}

// ReceiverTemplatesOverlap assumes open receiver templates cover the entire
// nominal family, not arbitrary partial patterns. Exact closed receivers
// may have independent methods unless a family-wide method already exists.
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
		if v.Kind()!=Variable||out[v.ID()]!=nil{return nil,false}
		out[v.ID()]=b[i]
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
