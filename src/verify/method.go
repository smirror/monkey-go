package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Only the exact local binding selected by the checker can be expanded.
// No method-name search or dynamic/interface dispatch is performed here.
func (e *encoder) checkedMethodCall(n *ast.CallExpression,id semantic.BindingID,result *types.Type,env bindings,allowShared bool)(term,error){
	fn,ok:=e.functions[id]
	if !ok{return term{},unsupported(n,"method body is not available in this verification unit")}
	target:=n.Function
	if index,explicit:=target.(*ast.IndexExpression);explicit&&e.analysis.TypeApplications[index]{
		target=index.Left
	}
	field,ok:=target.(*ast.FieldExpression)
	if !ok{return term{},unsupported(n,"missing checked method receiver")}
	bound:=e.nodeType(n.Function)
	receiver:=e.nodeType(field.Left)
	if bound.Kind()!=types.Function||!types.Concrete(bound)||!types.Concrete(receiver){
		return term{},unsupported(n,"method requires a concrete checked signature")
	}
	params:=append([]types.Parameter{{Type:receiver}},bound.Parameters()...)
	instance,err:=types.Callable(params,bound.Arguments()[0])
	if err!=nil||!types.Equal(instance.Arguments()[0],result){
		return term{},unsupported(n,"method result specialization")
	}
	if fn.typ.Kind()!=types.Quantified&&!types.Equal(fn.typ,instance){
		return term{},unsupported(n,"method signature mismatch")
	}
	// The receiver is evaluated exactly once, before the eager arguments.
	exprs:=append([]ast.Expression{field.Left},n.Arguments...)
	args:=make([]term,0,len(exprs))
	for _,expr:=range exprs{
		t,err:=e.expression(expr,env)
		if err!=nil{return term{},err}
		if t.typ.Kind()==types.Ref&&!allowShared{return term{},unsupported(expr,"shared Ref calls require a stateful statement or initializer")}
		args=append(args,t)
	}
	out,err:=e.applyInstance(n,fn,instance,args)
	if err==nil&&!types.Equal(out.typ,result){return term{},unsupported(n,"method call result type mismatch")}
	return out,err
}

// checkedConstraintWitness uses only concrete conformance evidence recorded
// by the checker. Coherence makes a local witness unique for a receiver and
// nominal contract. Do not infer conformance from the receiver's method names
// or reconstruct a declaration-order registry in the verifier.
func(e *encoder) checkedConstraintWitness(n *ast.CallExpression,contract *types.Interface)(semantic.BindingID,error){
	field,ok:=n.Function.(*ast.FieldExpression)
	if !ok{return 0,unsupported(n,"missing checked constrained receiver")}
	receiver:=e.nodeType(field.Left)
	switch receiver.Kind(){
	case types.Struct,types.Enum,types.Defined:
	default:return 0,unsupported(n,"constrained call requires a concrete nominal receiver")
	}
	if !types.Concrete(receiver){return 0,unsupported(n,"open constrained receiver")}
	required,ok:=contract.Method(field.Name.Literal)
	if !ok{return 0,unsupported(n,"missing checked constraint method")}
	var selected semantic.BindingID
	for _,w:=range e.analysis.ConstraintWitnesses{
		if !types.Equal(w.Argument,receiver)||!contract.Includes(w.Contract){continue}
		signature,ok:=w.Contract.Method(field.Name.Literal)
		if !ok||!types.Equal(signature,required){continue}
		if w.ImportedMethods[field.Name.Literal].Signature!=nil{
			return 0,unsupported(n,"imported constraint witness has no local body")
		}
		id:=w.Methods[field.Name.Literal]
		if id==0{continue}
		if selected!=0&&selected!=id{return 0,unsupported(n,"ambiguous checked constraint witness")}
		selected=id
	}
	if selected==0{return 0,unsupported(n,"missing concrete checked constraint witness")}
	return selected,nil
}
