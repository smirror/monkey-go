package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) widen(n ast.Node,value term,target *types.Type)(term,error){
	if types.Equal(value.typ,target){return value,nil}
	if err:=e.register(target);err!=nil{return term{},unsupported(n,err.Error())}
	if !types.Assignable(value.typ,target){return term{},unsupported(n,"unsupported type widening")}
	if value.typ.Kind()==types.Never{return term{e.placeholder(target),"false",target},nil}
	if value.typ.Kind()==types.Union{return e.convertUnion(n,value,target,false)}
	if target.Kind()==types.Union{return e.intoUnion(n,value,target,false)}
	if target.Kind()==types.Option {
		if value.typ.Kind()==types.None{return term{e.layouts[target.ID()].ctor(0),value.safe,target},nil}
		if value.typ.Kind()==types.Option{return e.convertOption(n,value,target,false)}
	}
	if value.typ.Kind()==types.Result && target.Kind()==types.Result{return e.convertResult(n,value,target,false)}
	return term{},unsupported(n,"unsupported type widening")
}

func (e *encoder) refine(n ast.Node,value term,target *types.Type)(term,error){
	if types.Equal(value.typ,target){return value,nil}
	if types.Assignable(value.typ,target){return e.widen(n,value,target)}
	if err:=e.register(target);err!=nil{return term{},unsupported(n,err.Error())}
	if value.typ.Kind()==types.Union{return e.convertUnion(n,value,target,true)}
	if target.Kind()==types.Union{return e.intoUnion(n,value,target,true)}
	if target.Kind()==types.None && value.typ.Kind()==types.Option {
		l:=e.layouts[value.typ.ID()]
		return term{e.layouts[target.ID()].ctor(0),all(value.safe,l.test(0,value.value)),target},nil
	}
	if value.typ.Kind()==types.Option && target.Kind()==types.Option{return e.convertOption(n,value,target,true)}
	if value.typ.Kind()==types.Result && target.Kind()==types.Result{return e.convertResult(n,value,target,true)}
	// Incompatible alternatives cannot satisfy this checked narrowing.
	// Keep the failure as an explicit safety obligation, never an assumption.
	return term{e.placeholder(target),"false",target},nil
}

func (e *encoder) compareAggregate(n ast.Node,a,b term)(string,error){
	if a.typ.Kind()==types.Ref || b.typ.Kind()==types.Ref {
		if a.typ.Kind()!=types.Ref || b.typ.Kind()!=types.Ref {return "",unsupported(n,"unsupported Ref comparison")}
		return app("=",a.value,b.value),nil
	}
	return e.equalAcross(a.typ,a.value,b.typ,b.value)
}

func (e *encoder) quantifiedIndex(sequence string,body func(string)(string,error))(string,error){
	e.next++
	index:=fmt.Sprintf("qi%d",e.next)
	value,err:=body(index);if err!=nil {return "",err}
	if value=="true" {return "true",nil}
	inside:=all(app("<=","0",index),app("<",index,app("seq.len",sequence)))
	return "(forall (("+index+" Int)) "+app("=>",inside,value)+")",nil
}

func (e *encoder) validSequence(t *types.Type,value string)(string,error){
	inside,err:=e.quantifiedIndex(value,func(index string)(string,error){
		return e.valid(t.Arguments()[0],app("seq.nth",value,index))
	});if err!=nil {return "",err}
	return all(inRange(app("seq.len",value),types.I64),inside),nil
}

func (e *encoder) validMatrix(t *types.Type,value string)(string,error){
	l:=e.layouts[t.ID()]
	rows,cols,data:=l.field(0,0,value),l.field(0,1,value),l.field(0,2,value)
	valid,err:=e.valid(l.variants[0][2],data);if err!=nil {return "",err}
	return all(inRange(rows,types.I64),inRange(cols,types.I64),app(">",rows,"0"),app(">",cols,"0"),app("=",app("*",rows,cols),app("seq.len",data)),valid),nil
}

func semanticEqualityRequired(t *types.Type)bool {
	if t.Kind()==types.Float || t.Kind()==types.Union {return true}
	for _,child:=range t.Arguments(){if semanticEqualityRequired(child){return true}}
	for _,field:=range t.Fields(){if semanticEqualityRequired(field.Type){return true}}
	for _,variant:=range t.Variants(){for _,payload:=range variant.Payload{if semanticEqualityRequired(payload){return true}}}
	return false
}

func (e *encoder) equalSequence(t *types.Type,a,b string)(string,error){
	if !semanticEqualityRequired(t) {return app("=",a,b),nil}
	inside,err:=e.quantifiedIndex(a,func(index string)(string,error){
		return e.equalValue(t.Arguments()[0],app("seq.nth",a,index),app("seq.nth",b,index))
	});if err!=nil {return "",err}
	return all(app("=",app("seq.len",a),app("seq.len",b)),inside),nil
}

func (e *encoder) sequenceLiteral(n ast.Node,array *types.Type,items []ast.Expression,env bindings)(term,error){
	if array.Kind()!=types.Array {return term{},unsupported(n,"array literal layout")}
	if err:=e.register(array);err!=nil {return term{},unsupported(n,err.Error())}
	element:=array.Arguments()[0]
	var units,safety []string
	for _,expr:=range items{
		value,err:=e.expression(expr,env);if err!=nil {return term{},err}
		value,err=e.widen(expr,value,element);if err!=nil {return term{},err}
		units=append(units,app("seq.unit",value.value))
		safety=append(safety,value.safe)
	}
	value:=app("as seq.empty",e.sort(array))
	if len(units)==1 {value=units[0]} else if len(units)>1 {value=app("seq.++",units...)}
	return e.result(array,value,all(safety...)),nil
}

func (e *encoder) arrayLiteral(n *ast.ArrayLiteral,t *types.Type,env bindings)(term,error){
	return e.sequenceLiteral(n,t,n.Elements,env)
}
func (e *encoder) matrixLiteral(n *ast.MatrixLiteral,t *types.Type,env bindings)(term,error){
	if t.Kind()!=types.Matrix || !n.ValidShape(){return term{},unsupported(n,"matrix literal shape")}
	l:=e.layouts[t.ID()]
	data,err:=e.sequenceLiteral(n,l.variants[0][2],n.Elements,env);if err!=nil {return term{},err}
	return e.result(t,l.construct(0,[]string{strconv.Itoa(n.Rows),strconv.Itoa(n.Columns),data.value}),data.safe),nil
}

func (e *encoder) tag(n ast.Node,tag string,items []ast.Expression,t *types.Type,env bindings)(term,error){
	switch tag {
	case "none":
		if len(items)!=0 || (t.Kind()!=types.None && t.Kind()!=types.Option) {return term{},unsupported(n,"None constructor layout")}
		return e.result(t,e.layouts[t.ID()].ctor(0),"true"),nil
	case "ok","err":
		if len(items)!=1 || t.Kind()!=types.Result {return term{},unsupported(n,"Result constructor layout")}
		v:=0;if tag=="err"{v=1}
		return e.constructFields(n,t,v,items,env)
	case "some":
		if len(items)!=1 || t.Kind()!=types.Option {return term{},unsupported(n,"Some constructor layout")}
		return e.constructFields(n,t,1,items,env)
	default:return term{},unsupported(n,"unsupported tagged constructor")
	}
}

// Normalize in mathematical integers: a negative source i64 plus a valid
// nonnegative length cannot overflow its source range.
func position(length,index string)(string,string){
	p:=app("ite",app("<",index,"0"),app("+",length,index),index)
	return p,all(app("<=","0",p),app("<",p,length))
}

func (e *encoder) lookupValue(n ast.Node,t,element *types.Type,present,value,safe string,explicit bool)(term,error){
	if explicit {
		if t.Kind()!=types.Option || !types.Equal(t.Arguments()[0],element){return term{},unsupported(n,"get must preserve its checked Option type")}
		l:=e.layouts[t.ID()]
		return e.result(t,app("ite",present,l.construct(1,[]string{value}),l.ctor(0)),safe),nil
	}
	// A raw read removes only the outer lookup tag. Its result may itself
	// be a union or Option (including a stored None).
	if err:=e.register(types.NoneType);err!=nil{return term{},err}
	found,err:=e.widen(n,term{value,"true",element},t);if err!=nil{return term{},err}
	absent,err:=e.widen(n,term{e.layouts[types.NoneType.ID()].ctor(0),"true",types.NoneType},t);if err!=nil{return term{},err}
	return e.result(t,app("ite",present,found.value,absent.value),all(safe,app("ite",present,found.safe,absent.safe))),nil
}

func (e *encoder) collectionLookup(n ast.Node,receiver term,coords []term,t *types.Type,eager bool)(term,error){
	if receiver.typ.Kind()==types.HashMap{return e.mapLookup(n,receiver,coords,t,eager)}
	for _,coord:=range coords {if !types.Equal(coord.typ,types.I64){return term{},unsupported(n,"coordinates must be i64")}}
	switch receiver.typ.Kind(){
	case types.Array:
		if len(coords)!=1 {return term{},unsupported(n,"array lookup arity")}
		p,present:=position(app("seq.len",receiver.value),coords[0].value)
		return e.lookupValue(n,t,receiver.typ.Arguments()[0],present,app("seq.nth",receiver.value,p),all(receiver.safe,coords[0].safe),eager)
	case types.Matrix:
		if len(coords)!=2 {return term{},unsupported(n,"matrix lookup arity")}
		l:=e.layouts[receiver.typ.ID()]
		rows,cols,data:=l.field(0,0,receiver.value),l.field(0,1,receiver.value),l.field(0,2,receiver.value)
		row,rowPresent:=position(rows,coords[0].value)
		col,colPresent:=position(cols,coords[1].value)
		colSafe:=coords[1].safe
		if !eager {colSafe=app("=>",rowPresent,colSafe)}
		index:=app("+",app("*",row,cols),col)
		return e.lookupValue(n,t,receiver.typ.Arguments()[0],all(rowPresent,colPresent),app("seq.nth",data,index),all(receiver.safe,coords[0].safe,colSafe),eager)
	default:return term{},unsupported(n,"unsupported collection lookup")
	}
}

func (e *encoder) index(n *ast.IndexExpression,t *types.Type,env bindings)(term,error){
	if e.analysis.TypeApplications[n]{return term{},unsupported(n,"type application is not indexing")}
	if e.nodeType(n.Left).Kind()==types.Tuple{return e.tupleIndex(n,t,env)}
	receiver,err:=e.expression(n.Left,env);if err!=nil {return term{},err}
	var coords []term
	for _,expr:=range n.Indices(){v,err:=e.expression(expr,env);if err!=nil {return term{},err};coords=append(coords,v)}
	return e.collectionLookup(n,receiver,coords,t,false)
}

func (e *encoder) collectionMethod(n *ast.CallExpression,field *ast.FieldExpression,t *types.Type,env bindings)(term,error){
	if e.analysis.MethodCalls[n]!=0 || e.analysis.ConstraintCalls[n]!=nil || e.analysis.ImportedMethodCalls[n].Receiver!=nil {
		return term{},unsupported(n,"user or constrained method call")
	}
	receiver,err:=e.expression(field.Left,env);if err!=nil {return term{},err}
	var args []term
	for _,expr:=range n.Arguments {value,err:=e.expression(expr,env);if err!=nil {return term{},err};args=append(args,value)}
	switch receiver.typ.Kind(){
	case types.Ref:
		if field.Name.Literal=="read" && len(args)==0 {return e.readLocalRef(n,receiver,t)}
		return term{},unsupported(n,"Ref writes must be standalone statements")
	case types.HashMap:
		if field.Name.Literal=="get" {return e.collectionLookup(n,receiver,args,t,true)}
	case types.Array:
		return e.arrayMethod(n,field.Name.Literal,receiver,args,t)
	case types.Matrix:
		if field.Name.Literal=="get" {return e.collectionLookup(n,receiver,args,t,true)}
		if field.Name.Literal=="shape" && len(args)==0 && t.Kind()==types.Tuple {
			l:=e.layouts[receiver.typ.ID()]
			return e.result(t,e.layouts[t.ID()].construct(0,[]string{l.field(0,0,receiver.value),l.field(0,1,receiver.value)}),receiver.safe),nil
		}
	case types.Tuple:
		if field.Name.Literal=="len" && len(args)==0 && types.Equal(t,types.I64) {
			return e.result(t,strconv.Itoa(len(receiver.typ.Arguments())),receiver.safe),nil
		}
	case types.Result:
		return e.resultMethod(n,field.Name.Literal,receiver,args,t)
	case types.Option,types.None:
		return e.optionMethod(n,field.Name.Literal,receiver,args,t)
	}
	return term{},unsupported(n,"unsupported collection method "+field.Name.Literal)
}

func (e *encoder) arrayMethod(n ast.Node,name string,receiver term,args []term,t *types.Type)(term,error){
	length:=app("seq.len",receiver.value)
	switch name {
	case "len":
		if len(args)==0 && types.Equal(t,types.I64){return e.result(t,length,receiver.safe),nil}
	case "get":
		return e.collectionLookup(n,receiver,args,t,true)
	case "first","last":
		if len(args)==0 {
			p:="0";if name=="last"{p="(- 1)"}
			return e.collectionLookup(n,receiver,[]term{{p,"true",types.I64}},t,true)
		}
	case "push":
		if len(args)==1 && types.Equal(t,receiver.typ){
			arg,err:=e.widen(n,args[0],t.Arguments()[0]);if err!=nil {return term{},err}
			value:=e.define(e.sort(t),app("seq.++",receiver.value,app("seq.unit",arg.value)))
			return e.result(t,value,all(receiver.safe,arg.safe,inRange(app("seq.len",value),types.I64))),nil
		}
	case "rest":
		if len(args)==0 && types.Equal(t,receiver.typ){
			value:=app("seq.extract",receiver.value,"1",app("-",length,"1"))
			empty:=app("as seq.empty",e.sort(t))
			return e.result(t,app("ite",app("=","0",length),empty,value),receiver.safe),nil
		}
	}
	return term{},unsupported(n,"unsupported array method "+name)
}

func (e *encoder) optionMethod(n ast.Node,name string,receiver term,args []term,t *types.Type)(term,error){
	l:=e.layouts[receiver.typ.ID()]
	present:="false";if receiver.typ.Kind()==types.Option{present=l.test(1,receiver.value)}
	switch name {
	case "isSome":
		if len(args)==0 && types.Equal(t,types.Bool){return e.result(t,present,receiver.safe),nil}
	case "unwrapOr":
		if len(args)==1 {
			fallback,err:=e.widen(n,args[0],t);if err!=nil {return term{},err}
			safe:=all(receiver.safe,fallback.safe)
			if receiver.typ.Kind()==types.None{return e.result(t,fallback.value,safe),nil}
			value,err:=e.widen(n,term{l.field(1,0,receiver.value),"true",receiver.typ.Arguments()[0]},t);if err!=nil {return term{},err}
			return e.result(t,app("ite",present,value.value,fallback.value),safe),nil
		}
	}
	return term{},unsupported(n,"unsupported Option method "+name)
}
