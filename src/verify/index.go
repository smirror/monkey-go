package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

// Match the checker's literal-position rule, not general constant folding:
// computed positions have the union-of-elements-or-None result type.
func tupleLiteralPosition(n ast.Expression)(int64,bool){
	switch x:=n.(type){
	case *ast.IntegerLiteral:return x.Value,true
	case *ast.PrefixExpression:
		if x.Operator=="-" {if v,ok:=x.Right.(*ast.IntegerLiteral);ok{return -v.Value,true}}
	}
	return 0,false
}

func tuplePayload(t *types.Type,index ast.Expression)(*types.Type,error){
	elements:=t.Arguments()
	if p,known:=tupleLiteralPosition(index);known{
		if i,ok:=sequence.Position(len(elements),p);ok{return elements[i],nil}
		return types.NeverType,nil
	}
	if len(elements)==0{return types.NeverType,nil}
	return types.Join(elements...)
}

func (e *encoder) absentRead(n ast.Node,t *types.Type)(term,error){
	if err:=e.register(types.NoneType);err!=nil{return term{},err}
	return e.widen(n,term{e.layouts[types.NoneType.ID()].ctor(0),"true",types.NoneType},t)
}

// A Tuple lookup selects the checked field's actual descriptor before
// widening. No cast through a common scalar sort and no forced tag erasure.
func (e *encoder) tupleLookup(n ast.Node,r term,syntax ast.Expression,index term,t *types.Type,explicit bool)(term,error){
	if !types.Equal(index.typ,types.I64){return term{},unsupported(n,"tuple coordinate must be i64")}
	fields:=r.typ.Arguments()
	l:=e.layouts[r.typ.ID()]
	safe:=all(r.safe,index.safe)
	if i,known:=tupleLiteralPosition(syntax);known{
		pos,ok:=sequence.Position(len(fields),i)
		if !ok {
			if explicit{
				if t.Kind()!=types.Option || t.Arguments()[0].Kind()!=types.Never{return term{},unsupported(n,"absent tuple get result")}
				return e.result(t,e.layouts[t.ID()].ctor(0),safe),nil
			}
			none,err:=e.absentRead(n,t);if err!=nil{return term{},err}
			return e.result(t,none.value,all(safe,none.safe)),nil
		}
		v:=term{l.field(0,pos,r.value),"true",fields[pos]}
		if explicit{return e.lookupValue(n,t,v.typ,"true",v.value,safe,true)}
		out,err:=e.widen(n,v,t);if err!=nil{return term{},err}
		return e.result(t,out.value,all(safe,out.safe)),nil
	}
	p,_:=position(strconv.Itoa(len(fields)),index.value)
	var absent term
	var err error
	if explicit {
		if t.Kind()!=types.Option{return term{},unsupported(n,"tuple get result")}
		absent=term{e.layouts[t.ID()].ctor(0),"true",t}
	}else{absent,err=e.absentRead(n,t);if err!=nil{return term{},err}}
	value,valid:=absent.value,absent.safe
	for i,field:=range fields{
		if err:=e.charge();err!=nil{return term{},err}
		item:=term{l.field(0,i,r.value),"true",field}
		var part term
		if explicit{
			item,err=e.widen(n,item,t.Arguments()[0]);if err!=nil{return term{},err}
			part=term{e.layouts[t.ID()].construct(1,[]string{item.value}),item.safe,t}
		}else{
			part,err=e.widen(n,item,t);if err!=nil{return term{},err}
		}
		hit:=app("=",p,strconv.Itoa(i))
		value=app("ite",hit,part.value,value)
		valid=app("ite",hit,part.safe,valid)
	}
	return e.result(t,value,all(safe,valid)),nil
}

func(e *encoder) index(n *ast.IndexExpression,t *types.Type,env bindings)(term,error){
	if e.analysis.TypeApplications[n]{return term{},unsupported(n,"type application is not indexing")}
	r,err:=e.expression(n.Left,env);if err!=nil{return term{},err}
	return e.readCoordinates(n,r,n.Indices(),t,env)
}

// Intermediate get is explicit Option: a stored None is not confused with
// a missing outer slot. Later coordinates are translated but their safety
// obligations are guarded by every preceding successful lookup.
func(e *encoder) readCoordinates(n ast.Node,r term,indices []ast.Expression,t *types.Type,env bindings)(term,error){
	if len(indices)==0{return term{},unsupported(n,"missing subscript coordinate")}
	if err:=e.charge();err!=nil{return term{},err}
	if r.typ.Kind()==types.Tensor {
		coords,err:=e.tensorCoordinates(indices,env)
		if err!=nil{return term{},err}
		return e.collectionLookup(n,r,coords,t,false)
	}
	if r.typ.Kind()==types.Matrix{
		if len(indices)!=2{return term{},unsupported(n,"matrix requires two final coordinates")}
		row,err:=e.expression(indices[0],env);if err!=nil{return term{},err}
		col,err:=e.expression(indices[1],env);if err!=nil{return term{},err}
		return e.collectionLookup(n,r,[]term{row,col},t,false)
	}
	index,err:=e.expression(indices[0],env);if err!=nil{return term{},err}
	if len(indices)==1 {
		if r.typ.Kind()==types.Tuple{return e.tupleLookup(n,r,indices[0],index,t,false)}
		return e.collectionLookup(n,r,[]term{index},t,false)
	}
	var payload *types.Type
	switch r.typ.Kind(){
	case types.Array:payload=r.typ.Arguments()[0]
	case types.HashMap:payload=r.typ.Arguments()[1]
	case types.Tuple:
		payload,err=tuplePayload(r.typ,indices[0]);if err!=nil{return term{},err}
	default:return term{},unsupported(n,"unsupported intermediate subscript receiver")
	}
	opt,err:=types.Apply(types.Option,payload);if err!=nil{return term{},err}
	if err=e.register(opt);err!=nil{return term{},err}
	var found term
	if r.typ.Kind()==types.Tuple{found,err=e.tupleLookup(n,r,indices[0],index,opt,true)}else{found,err=e.collectionLookup(n,r,[]term{index},opt,true)}
	if err!=nil{return term{},err}
	absent,err:=e.absentRead(n,t);if err!=nil{return term{},err}
	if payload.Kind()==types.Never{
		// The checker stops annotating coordinates after a statically absent
		// Tuple position. Runtime returns None before evaluating them.
		return e.result(t,absent.value,all(found.safe,absent.safe)),nil
	}
	l:=e.layouts[opt.ID()]
	present:=l.test(1,found.value)
	rest,err:=e.readCoordinates(n,term{l.field(1,0,found.value),"true",payload},indices[1:],t,env);if err!=nil{return term{},err}
	return e.result(t,app("ite",present,rest.value,absent.value),all(found.safe,app("ite",present,rest.safe,absent.safe))),nil
}
