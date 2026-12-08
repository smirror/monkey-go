package verify

import (
	"cmp"
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
	"strconv"
	"strings"
)

func (e *encoder) mapOptionType(t *types.Type)*types.Type{
	opt,_:=types.Apply(types.Option,t.Arguments()[1])
	return opt
}

func (e *encoder) mapOption(t *types.Type)layout{
	return e.layouts[e.mapOptionType(t).ID()]
}

func (e *encoder) registerMap(t *types.Type)error{
	args:=t.Arguments()
	if !types.Concrete(t) || (args[0].Kind()!=types.Integer && args[0].Kind()!=types.Boolean){
		return fmt.Errorf("HashMap requires a closed integer or Bool key type")
	}
	if err:=e.register(args[0]);err!=nil{return err}
	opt:=e.mapOptionType(t)
	if err:=e.register(opt);err!=nil{return err}
	if e.layouts==nil{e.layouts=make(map[types.ID]layout)}
	e.layouts[t.ID()]=layout{name:app("Array",e.sort(args[0]),e.sort(opt))}
	return nil
}

// Never emit define-fun terms containing the bound variable: the returned
// body stays inside its own quantifier, including nested map/array domains.
func (e *encoder) quantifyMapKey(t *types.Type,body func(string)(string,error))(string,error){
	e.next++
	key:="mk"+strconv.Itoa(e.next)
	check,err:=body(key);if err!=nil{return "",err}
	return "(forall (("+key+" "+e.sort(t.Arguments()[0])+")) "+check+")",nil
}

func (e *encoder) validMap(t *types.Type,value string)(string,error){
	key:=t.Arguments()[0]
	opt:=e.mapOptionType(t)
	l:=e.mapOption(t)
	return e.quantifyMapKey(t,func(k string)(string,error){
		entry:=app("select",value,k)
		valid,err:=e.valid(opt,entry);if err!=nil{return "",err}
		if key.Kind()==types.Boolean{return valid,nil}
		return app("ite",inRange(k,key),valid,l.test(0,entry)),nil
	})
}

func (e *encoder) equalMap(t *types.Type,a,b string)(string,error){
	if !semanticEqualityRequired(t){return app("=",a,b),nil}
	return e.quantifyMapKey(t,func(k string)(string,error){
		return e.equalValue(e.mapOptionType(t),app("select",a,k),app("select",b,k))
	})
}

type mapPair struct{key,value term;rank string}

func (e *encoder) mapLiteral(n *ast.HashMapLiteral,t *types.Type,env bindings)(term,error){
	if t.Kind()!=types.HashMap{return term{},unsupported(n,"HashMap literal type")}
	args:=t.Arguments()
	keys:=make([]ast.Expression,0,len(n.Pairs))
	for key:=range n.Pairs{keys=append(keys,key)}
	// This order is for reproducible SMT output only. It is NOT runtime
	// evaluation order; duplicate winners are chosen symbolically below.
	slices.SortFunc(keys,func(a,b ast.Expression)int{
		if c:=cmp.Compare(a.Span().Start.Offset,b.Span().Start.Offset);c!=0{return c}
		return strings.Compare(a.String(),b.String())
	})
	var pairs []mapPair
	var safety []string
	for _,keyExpr:=range keys{
		key,err:=e.expression(keyExpr,env);if err!=nil{return term{},err}
		if !types.Equal(key.typ,args[0]){return term{},unsupported(keyExpr,"HashMap key type mismatch")}
		value,err:=e.expression(n.Pairs[keyExpr],env);if err!=nil{return term{},err}
		value,err=e.widen(n,value,args[1]);if err!=nil{return term{},err}
		safety=append(safety,key.safe,value.safe)
		pairs=append(pairs,mapPair{key:key,value:value})
	}
	l:=e.mapOption(t)
	out:=app("(as const "+e.sort(t)+")",l.ctor(0))
	if len(pairs)>1{
		// All orders are admitted. The ranks only describe an execution's
		// order, not a hidden assumption on the source inputs.
		var ranks []string
		for i:=range pairs{
			e.next++
			rank:="mr"+strconv.Itoa(e.next)
			pairs[i].rank=rank
			ranks=append(ranks,rank)
			fmt.Fprintf(&e.out,"(declare-const %s Int)\n(assert %s)\n",rank,all(app("<=","0",rank),app("<",rank,strconv.Itoa(len(pairs)))))
		}
		fmt.Fprintf(&e.out,"(assert %s)\n",app("distinct",ranks...))
	}
	for i,p:=range pairs{
		var winners []string
		for j,q:=range pairs{
			if i==j{continue}
			if err:=e.charge();err!=nil{return term{},err}
			winners=append(winners,app("or",app("distinct",p.key.value,q.key.value),app(">",p.rank,q.rank)))
		}
		stored:=app("store",out,p.key.value,l.construct(1,[]string{p.value.value}))
		if len(winners)>0{stored=app("ite",all(winners...),stored,out)}
		out=e.define(e.sort(t),stored)
	}
	return e.result(t,out,all(safety...)),nil
}

func (e *encoder) mapLookup(n ast.Node,receiver term,coords []term,t *types.Type,explicit bool)(term,error){
	args:=receiver.typ.Arguments()
	if len(coords)!=1||!types.Equal(coords[0].typ,args[0]){return term{},unsupported(n,"HashMap requires one key of its declared type")}
	opt:=e.mapOptionType(receiver.typ)
	l:=e.mapOption(receiver.typ)
	entry:=e.define(e.sort(opt),app("select",receiver.value,coords[0].value))
	safe:=all(receiver.safe,coords[0].safe)
	if explicit{
		if !types.Equal(t,opt){return term{},unsupported(n,"HashMap get result type")}
		return e.result(t,entry,safe),nil
	}
	return e.lookupValue(n,t,args[1],l.test(1,entry),l.field(1,0,entry),safe,false)
}
