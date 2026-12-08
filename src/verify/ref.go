package verify

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
)

// Ref identities never enter the SMT value domain of an external input,
// aggregate or return. Internal calls may borrow explicitly passed cells.
// Allocation sites are unfolded in order, producing fresh concrete identities.
func (e *encoder) bindLocalRef(n ast.Expression,t *types.Type,env bindings)(term,error){
	if call,ok:=n.(*ast.CallExpression);ok {
		name,ok:=call.Function.(*ast.Identifier)
		if !ok || name.Value!="ref" || e.analysis.References[name].Access!=semantic.BuiltinAccess || len(call.Arguments)!=1 || !types.Equal(e.nodeType(call),t) {
			return term{},unsupported(n,"local Ref allocation requires the resolved builtin ref")
		}
		payload:=t.Arguments()[0]
		if err:=e.register(payload);err!=nil{return term{},unsupported(n,err.Error())}
		v,err:=e.expression(call.Arguments[0],env);if err!=nil{return term{},err}
		v,err=e.widen(n,v,payload);if err!=nil{return term{},err}
		e.next++
		key:=fmt.Sprintf("%d",e.next)
		e.localHeap[key]=term{v.value,"true",payload}
		return term{key,v.safe,t},nil
	}
	return e.localRefValue(n,t,env)
}

func (e *encoder) localRefValue(n ast.Expression,t *types.Type,env bindings)(term,error){
	id,ok:=n.(*ast.Identifier)
	if !ok || !e.localRefEffects{return term{},unsupported(n,"only nonescaping local Ref identifiers are supported")}
	ref:=e.analysis.References[id]
	v,ok:=env[ref.Binding]
	if !ok || ref.Use!=semantic.Read || !types.Equal(v.typ,t){return term{},unsupported(n,"nonlocal or incompatible Ref")}
	if _,ok:=e.localHeap[v.value];!ok{return term{},unsupported(n,"Ref escapes its invocation")}
	return v,nil
}

func (e *encoder) localWriteCall(n ast.Expression)(*ast.CallExpression,bool){
	call,ok:=n.(*ast.CallExpression);if !ok{return nil,false}
	field,ok:=call.Function.(*ast.FieldExpression)
	if !ok || field.Name.Literal!="write" || e.nodeType(field.Left).Kind()!=types.Ref{return nil,false}
	return call,true
}

func (e *encoder) writeLocalRef(n *ast.CallExpression,env bindings)(term,error){
	field:=n.Function.(*ast.FieldExpression)
	if len(n.Arguments)!=1 || !types.Equal(e.nodeType(n),types.UnitType) || e.analysis.MethodCalls[n]!=0 || e.analysis.ConstraintCalls[n]!=nil || e.analysis.ImportedMethodCalls[n].Receiver!=nil {
		return term{},unsupported(n,"unsupported Ref write")
	}
	r,err:=e.expression(field.Left,env);if err!=nil{return term{},err}
	v,err:=e.expression(n.Arguments[0],env);if err!=nil{return term{},err}
	payload,ok:=e.localHeap[r.value]
	if !ok{return term{},unsupported(n,"Ref escapes its invocation")}
	v,err=e.widen(n,v,payload.typ);if err!=nil{return term{},err}
	e.localHeap[r.value]=term{v.value,"true",payload.typ}
	return term{"true",all(r.safe,v.safe),types.UnitType},nil
}

func (e *encoder) readLocalRef(n ast.Node,r term,t *types.Type)(term,error){
	v,ok:=e.localHeap[r.value]
	if !ok || !types.Equal(v.typ,t){return term{},unsupported(n,"invalid local Ref read")}
	return e.result(t,v.value,r.safe),nil
}

// scopedBlock evaluates a symbolic alternative against a private heap
// snapshot. Its caller decides whether that alternative actually ran.
func (e *encoder) scopedBlock(n *ast.BlockStatement,env bindings,allowState bool)(term,map[string]term,error){
	before:=e.localHeap
	e.localHeap=maps.Clone(before)
	defer func(){e.localHeap=before}()
	value,err:=e.block(n,env,false,allowState)
	return value,e.localHeap,err
}

// Only preexisting cells can escape a branch/iteration. Fresh branch
// allocations cannot be stored in aggregates, rebound or returned as Ref.
func (e *encoder) mergeHeap(after map[string]term,run string){
	for _,key:=range slices.Sorted(maps.Keys(e.localHeap)){
		old,next:=e.localHeap[key],after[key]
		if old.value!=next.value {
			e.localHeap[key]=term{e.define(e.sort(old.typ),app("ite",run,next.value,old.value)),"true",old.typ}
		}
	}
}
