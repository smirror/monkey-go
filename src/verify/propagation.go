package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// The continuation is distinct from safety. A recoverable failure stops the
// current invocation but is not an arithmetic error. Strict expressions
// record each child's safety before a later child can terminate the path.
type propagationFlow struct {
	result *types.Type
	active, failure, safe string
}

func (p *propagationFlow) require(e *encoder,safe string){
	if safe!="true" {p.safe=e.define("Bool",all(p.safe,app("=>",p.active,safe)))}
}

func hasPropagation(node ast.Node)bool{
	found:=false
	ast.Rewrite(node,func(n ast.Node)(ast.Node,bool){
		if found{return n,false}
		switch n.(type){
		case *ast.FunctionLiteral,*ast.MacroLiteral:return n,false
		case *ast.PropagateExpression:found=true;return n,false
		}
		return n,true
	})
	return found
}

// Only strict, pure expression contexts participate in this first
// continuation encoding. Do not accidentally run both branches of a
// conditional or an unevaluated coordinate in the continuation.
func (e *encoder) strictPropagation(n ast.Expression)error{
	var problem error
	ast.Rewrite(n,func(node ast.Node)(ast.Node,bool){
		if problem!=nil{return node,false}
		switch x:=node.(type){
		case *ast.IfExpression,*ast.MatchExpression,*ast.FunctionLiteral,*ast.MacroExpansion,*ast.MacroLiteral,*ast.HashMapLiteral:
			problem=unsupported(node,"propagation requires a strict expression")
		case *ast.InfixExpression:
			switch x.Operator{
			case "&&","||","=","+=","-=","*=","/=":problem=unsupported(node,"propagation in short-circuit or assignment expression")
			}
		case *ast.IndexExpression:
			if !e.analysis.TypeApplications[x] && len(x.Indices())!=1 {problem=unsupported(node,"propagation in a multi-coordinate expression")}
		case *ast.CallExpression:
			if field,ok:=x.Function.(*ast.FieldExpression);ok && field.Name.Literal=="write" && e.nodeType(field.Left).Kind()==types.Ref {
				problem=unsupported(node,"propagation in a Ref write")
			}
		}
		return node,problem==nil
	})
	return problem
}

func (e *encoder) propagationStatement(stmt ast.Statement)error{
	var expression ast.Expression
	switch n:=stmt.(type){
	case *ast.LetStatement:
		if n.Mutable || n.Constant || e.bindingType(e.analysis.Declarations[n.Name]).Kind()==types.Ref{return unsupported(n,"propagation requires an immutable value initializer")}
		expression=n.Value
	case *ast.ExpressionStatement:expression=n.Expression
	case *ast.ReturnStatement:expression=n.ReturnValue
	default:return unsupported(stmt,"propagation in a loop or other nested statement")
	}
	return e.strictPropagation(expression)
}

func (e *encoder) functionBlock(block *ast.BlockStatement,result *types.Type,env bindings)(term,error){
	if needsReturnControl(block){
		if hasPropagation(block){return term{},unsupported(block,"combining early return and failure propagation")}
		return e.structuredFunction(block,result,env)
	}
	if !hasPropagation(block){return e.block(block,env,true,true)}
	if result.Kind()!=types.Option && result.Kind()!=types.Result{return term{},unsupported(block,"propagation requires a tagged function result")}
	flow:=&propagationFlow{result:result,active:"true",failure:e.placeholder(result),safe:"true"}
	var last term
	for i,stmt:=range block.Statements{
		before:=flow.active
		heap:=maps.Clone(e.localHeap)
		contains:=hasPropagation(stmt)
		if contains{
			if err:=e.propagationStatement(stmt);err!=nil{return term{},err}
			e.propagation=flow
		}
		// Reuse the existing statement encoder without changing resolved AST
		// identities. A non-tail explicit return is still unsupported.
		part:=*block
		part.Statements=[]ast.Statement{stmt}
		value,err:=e.block(&part,env,i==len(block.Statements)-1,true)
		e.propagation=nil
		if err!=nil{return term{},err}
		flow.require(e,value.safe)
		// No heap write in a propagating expression is admitted; later
		// ordinary statements are skipped if an earlier operand failed.
		if before!="true" {
			after:=e.localHeap
			e.localHeap=heap
			e.mergeHeap(after,before)
			for key,v:=range after {if _,ok:=heap[key];!ok {e.localHeap[key]=v}}
		}
		last=value
	}
	if last.typ.Kind()==types.Never {
		flow.require(e,"false")
		last=term{e.placeholder(result),"true",result}
	}
	normal,err:=e.widen(block,last,result);if err!=nil{return term{},err}
	flow.require(e,normal.safe)
	return e.result(result,app("ite",flow.active,normal.value,flow.failure),flow.safe),nil
}

func (e *encoder) propagate(n *ast.PropagateExpression,t *types.Type,env bindings)(term,error){
	flow:=e.propagation
	if flow==nil{return term{},unsupported(n,"propagation outside a supported function-level strict expression")}
	operand,err:=e.expression(n.Operand,env);if err!=nil{return term{},err}
	l,dst:=e.layouts[operand.typ.ID()],e.layouts[flow.result.ID()]
	ok,payload,failure:="false","true",term{flow.failure,"true",flow.result}
	switch operand.typ.Kind(){
	case types.None:
		if flow.result.Kind()!=types.Option||t.Kind()!=types.Never{return term{},unsupported(n,"None propagation type")}
		failure.value=dst.ctor(0)
	case types.Option:
		if flow.result.Kind()!=types.Option||!types.Equal(t,operand.typ.Arguments()[0]){return term{},unsupported(n,"Option propagation type")}
		ok=l.test(1,operand.value)
		payload=l.field(1,0,operand.value)
		failure.value=dst.ctor(0)
	case types.Result:
		args:=operand.typ.Arguments()
		if flow.result.Kind()!=types.Result||!types.Equal(t,args[0]){return term{},unsupported(n,"Result propagation type")}
		ok=l.test(0,operand.value)
		payload=l.field(0,0,operand.value)
		if args[1].Kind()==types.Never {
			// There is no legal Err value for this operand.
			failure.safe="false"
		}else{
			errValue,err:=e.widen(n,term{l.field(1,0,operand.value),"true",args[1]},flow.result.Arguments()[1])
			if err!=nil{return term{},err}
			failure.value=dst.construct(1,[]string{errValue.value})
			failure.safe=errValue.safe
		}
	default:return term{},unsupported(n,"propagation requires Option or Result")
	}
	exits:=all(flow.active,app("not",ok))
	flow.safe=e.define("Bool",all(flow.safe,app("=>",exits,failure.safe)))
	flow.failure=e.define(e.sort(flow.result),app("ite",exits,failure.value,flow.failure))
	flow.active=e.define("Bool",all(flow.active,ok))
	return term{payload,"true",t},nil
}
