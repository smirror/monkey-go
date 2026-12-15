package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

// A captured slot retains the original parent, coordinates and layout.
// Rebuilding inside-out matches the interpreter's value updates without
// mutating copied aliases or evaluating index expressions a second time.
type valueSlot struct {
	parent term
	field int
	position,rows,cols,data string
}

func (s valueSlot) replace(e *encoder,v term)term {
	p:=s.parent
	switch p.typ.Kind(){
	case types.Struct:
		l:=e.layouts[p.typ.ID()]
		fields:=make([]string,len(l.variants[0]))
		for i:=range fields{fields[i]=l.field(0,i,p.value)}
		fields[s.field]=v.value
		return term{e.define(e.sort(p.typ),l.construct(0,fields)),"true",p.typ}
	case types.HashMap:
		opt:=e.mapOption(p.typ)
		value:=app("store",p.value,s.position,opt.construct(1,[]string{v.value}))
		return term{e.define(e.sort(p.typ),value),"true",p.typ}
	case types.Array:
		return term{e.define(e.sort(p.typ),sequenceReplace(p.value,s.position,v.value)),"true",p.typ}
	case types.Tensor:
		m:=e.sequenceLayout(p)
		data:=sequenceReplace(m.data,s.position,v.value)
		return e.result(p.typ,e.packSequence(p.typ,m.shape,data),"true")
	case types.Matrix:
		l:=e.layouts[p.typ.ID()]
		value:=l.construct(0,[]string{s.rows,s.cols,sequenceReplace(s.data,s.position,v.value)})
		return term{e.define(e.sort(p.typ),value),"true",p.typ}
	default:
		panic("unvalidated value update slot")
	}
}

func sequenceReplace(s,i,v string)string{
	next:=app("+",i,"1")
	return app("seq.++",app("seq.extract",s,"0",i),app("seq.unit",v),app("seq.extract",s,next,app("-",app("seq.len",s),next)))
}

func (e *encoder) captureValuePath(path ast.AssignmentPath,root term,env bindings,insert bool)(term,[]valueSlot,error){
	current:=root
	var slots []valueSlot
	for stepIndex,step:=range path.Steps{
		switch n:=step.(type){
		case *ast.FieldExpression:
			if current.typ.Kind()!=types.Struct || current.typ.IsModuleNamespace(){return term{},nil,unsupported(n,"assignment requires a record field")}
			pos,t,ok:=current.typ.FieldIndex(n.Name.Literal);if !ok{return term{},nil,unsupported(n,"unknown assignment field")}
			slots=append(slots,valueSlot{parent:current,field:pos})
			current=term{e.layouts[current.typ.ID()].field(0,pos,current.value),current.safe,t}
		case *ast.IndexExpression:
			if e.analysis.TypeApplications[n]{return term{},nil,unsupported(n,"type application in assignment")}
			indices:=n.Indices()
			for i:=0;i<len(indices);i++{
				if err:=e.charge();err!=nil{return term{},nil,err}
				if current.typ.Kind()==types.Tensor {
					coords,err:=e.tensorCoordinates(indices[i:],env)
					if err!=nil{return term{},nil,err}
					p:=e.tensorAddress(current,coords,false)
					slots=append(slots,valueSlot{parent:current,position:p.offset})
					current=term{p.item(),all(p.safe,p.present),current.typ.Arguments()[0]}
					break
				}
				if current.typ.Kind()==types.Matrix{
					if len(indices)-i!=2{return term{},nil,unsupported(n,"matrix update requires two coordinates")}
					a,err:=e.expression(indices[i],env);if err!=nil{return term{},nil,err}
					b,err:=e.expression(indices[i+1],env);if err!=nil{return term{},nil,err}
					if !types.Equal(a.typ,types.I64)||!types.Equal(b.typ,types.I64){return term{},nil,unsupported(n,"matrix coordinates must be i64")}
					l:=e.layouts[current.typ.ID()]
					rows,cols,data:=l.field(0,0,current.value),l.field(0,1,current.value),l.field(0,2,current.value)
					row,rowOK:=position(rows,a.value);col,colOK:=position(cols,b.value)
					p:=e.define("Int",app("+",app("*",row,cols),col))
					slots=append(slots,valueSlot{parent:current,position:p,rows:rows,cols:cols,data:data})
					current=term{app("seq.nth",data,p),all(current.safe,a.safe,rowOK,b.safe,colOK),current.typ.Arguments()[0]}
					break
				}
				if current.typ.Kind()==types.HashMap {
					key,err:=e.expression(indices[i],env);if err!=nil{return term{},nil,err}
					args:=current.typ.Arguments()
					if !types.Equal(args[0],key.typ){return term{},nil,unsupported(n,"HashMap key type mismatch")}
					opt:=e.mapOption(current.typ)
					entry:=e.define(e.sort(e.mapOptionType(current.typ)),app("select",current.value,key.value))
					present:=opt.test(1,entry)
					if insert && stepIndex==len(path.Steps)-1 && i==len(indices)-1 {present="true"}
					slots=append(slots,valueSlot{parent:current,position:key.value})
					current=term{opt.field(1,0,entry),all(current.safe,key.safe,present),args[1]}
					continue
				}
				if current.typ.Kind()!=types.Array{return term{},nil,unsupported(n,"unsupported indexed assignment container")}
				index,err:=e.expression(indices[i],env);if err!=nil{return term{},nil,err}
				if !types.Equal(index.typ,types.I64){return term{},nil,unsupported(n,"array coordinates must be i64")}
				p,inside:=position(app("seq.len",current.value),index.value)
				p=e.define("Int",p)
				slots=append(slots,valueSlot{parent:current,position:p})
				current=term{app("seq.nth",current.value,p),all(current.safe,index.safe,inside),current.typ.Arguments()[0]}
			}
		default:return term{},nil,unsupported(step,"unsupported assignment path")
		}
		if !types.Equal(current.typ,e.nodeType(step)){return term{},nil,unsupported(step,"assignment path type mismatch")}
	}
	return current,slots,nil
}

func (e *encoder) arrayForControl(n *ast.ForInStatement,env bindings,target loopTarget)(controlOutcome,error){
	out:=normalControl(controlUnit("true"))
	array,err:=e.expression(n.Iterable,env);if err!=nil{return controlOutcome{},err}
	element:=array.typ.Arguments()[0]
	id:=e.analysis.Declarations[n.Variable]
	if n.Pattern == nil && (id==0 || !types.Equal(e.bindingType(id),element)){return controlOutcome{},unsupported(n,"array iteration binding type")}
	// Capture the iterable once: rebinding the source local in the body
	// must not change the array being traversed.
	safe:=array.safe
	active:="true"
	for i:=0;i<=e.maxLoopIterations;i++{
		if err:=e.loopTick(n);err!=nil{return controlOutcome{},err}
		index:=strconv.Itoa(i)
		run:=e.define("Bool",all(active,app("<",index,app("seq.len",array.value))))
		if i==e.maxLoopIterations{
			safe=e.define("Bool",all(safe,app("not",run)))
			break
		}
		next:=maps.Clone(env)
		value:=app("seq.nth",array.value,index)
		condition:="true"
		if n.Pattern != nil {
			condition,err=e.pattern(n.Pattern,element,value,next)
			if err!=nil{return controlOutcome{},err}
		} else {
			next[id]=term{value,"true",element}
		}
		body,err:=e.scopedControlBlock(n.Body,next);if err!=nil{return controlOutcome{},err}
		safe=e.define("Bool",all(safe,app("=>",run,all(condition,body.value.safe))))
		e.mergeLoopState(env,next,run)
		active=e.loopTransition(target,run,body,&out)
	}
	out.value=controlUnit(safe)
	return out,nil
}
