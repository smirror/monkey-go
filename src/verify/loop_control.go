package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// A loop-body signal is 0 (normal), 1 (break), or 2 (continue).
// A nested loop consumes its own signal. Labels and nonlocal control
// still fail closed. Only statement-level if can carry a signal outward.
func hasLoopControl(n ast.Node)bool{
	found:=false
	ast.Rewrite(n,func(x ast.Node)(ast.Node,bool){
		if found{return x,false}
		switch x.(type){
		case *ast.WhileStatement,*ast.ForInStatement,*ast.FunctionLiteral,*ast.MacroLiteral:return x,false
		case *ast.BreakStatement,*ast.ContinueStatement:found=true;return x,false
		}
		return x,true
	})
	return found
}

func(e *encoder) scopedLoopBody(n *ast.BlockStatement,env bindings)(term,map[string]term,string,error){
	if !hasLoopControl(n){
		v,h,err:=e.scopedBlock(n,env,true)
		return v,h,"0",err
	}
	before:=e.localHeap
	e.localHeap=maps.Clone(before)
	defer func(){e.localHeap=before}()
	v,signal,err:=e.controlBlock(n,env)
	return v,e.localHeap,signal,err
}

// Each statement is evaluated against the current symbolic state, but only
// normal paths commit its effects or owe its safety obligations. A skipped
// declaration can exist symbolically; it cannot be read by an active path.
func(e *encoder) controlBlock(n *ast.BlockStatement,env bindings)(term,string,error){
	signal,safe:="0","true"
	for _,stmt:=range n.Statements{
		if err:=e.charge();err!=nil{return term{},"",err}
		run:=e.define("Bool",app("=",signal,"0"))
		next:=maps.Clone(env)
		before:=e.localHeap
		e.localHeap=maps.Clone(before)
		v,out,err:=e.controlStatement(n,stmt,next)
		after:=e.localHeap
		e.localHeap=before
		if err!=nil{return term{},"",err}
		safe=e.define("Bool",all(safe,app("=>",run,v.safe)))
		e.mergeLoopState(env,next,run)
		e.mergeHeap(after,run)
		// Preserve bindings introduced in the same lexical block for later
		// statements. Branch locals are not returned by controlStatement.
		for id,value:=range next{if _,ok:=env[id];!ok{env[id]=value}}
		for id,value:=range after{if _,ok:=e.localHeap[id];!ok{e.localHeap[id]=value}}
		signal=e.define("Int",app("ite",run,out,signal))
	}
	return term{"true",safe,types.UnitType},signal,nil
}

func(e *encoder) controlStatement(block *ast.BlockStatement,stmt ast.Statement,env bindings)(term,string,error){
	switch n:=stmt.(type){
	case *ast.BreakStatement:
		if n.Label.Present(){return term{},"",unsupported(n,"labeled break")}
		return term{"true","true",types.UnitType},"1",nil
	case *ast.ContinueStatement:
		if n.Label.Present(){return term{},"",unsupported(n,"labeled continue")}
		return term{"true","true",types.UnitType},"2",nil
	case *ast.ExpressionStatement:
		if branch,ok:=n.Expression.(*ast.IfExpression);ok && hasLoopControl(branch){
			return e.controlIf(branch,env)
		}
	}
	// Ordinary statements, including nested loops, keep the existing
	// encoder and its rejection of nested expression effects/early returns.
	one:=*block
	one.Statements=[]ast.Statement{stmt}
	v,err:=e.block(&one,env,false,true)
	return v,"0",err
}

func(e *encoder) controlIf(n *ast.IfExpression,env bindings)(term,string,error){
	cond,err:=e.expression(n.Condition,env);if err!=nil{return term{},"",err}
	if !types.Equal(cond.typ,types.Bool){return term{},"",unsupported(n,"loop control if requires Bool")}
	left,right:=maps.Clone(env),maps.Clone(env)
	a,heapA,signalA,err:=e.scopedLoopBody(n.Consequence,left)
	if err!=nil{return term{},"",err}
	b:=term{"true","true",types.UnitType}
	heapB:=maps.Clone(e.localHeap)
	signalB:="0"
	if n.Alternative!=nil{
		b,heapB,signalB,err=e.scopedLoopBody(n.Alternative,right)
		if err!=nil{return term{},"",err}
	}
	e.mergeLoopState(env,right,app("not",cond.value))
	e.mergeLoopState(env,left,cond.value)
	e.mergeHeap(heapB,app("not",cond.value))
	e.mergeHeap(heapA,cond.value)
	safe:=all(cond.safe,app("ite",cond.value,a.safe,b.safe))
	return term{"true",safe,types.UnitType},e.define("Int",app("ite",cond.value,signalA,signalB)),nil
}
