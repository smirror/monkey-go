package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type verifiedMatchArm struct{
	pattern string
	guard,body term
}

// Both selection and safety follow source order. An unsafe guard is
// observable only after its pattern succeeds, even if it would be false.
// Never treat guard safety as another condition that can fall through.
func(e *encoder)match(n *ast.MatchExpression,t *types.Type,env bindings)(term,error){
	subject,err:=e.expression(n.Subject,env)
	if err!=nil{return term{},err}
	arms:=make([]verifiedMatchArm,0,len(n.Arms))
	for _,arm:=range n.Arms{
		checked,err:=e.matchArm(arm,matchEncoding{node:n,subject:subject,target:t,env:env})
		if err!=nil{return term{},err}
		arms=append(arms,checked)
	}
	next:=term{e.placeholder(t),"false",t}
	for j:=len(arms)-1;j>=0;j--{next=e.selectMatchArm(arms[j],next)}
	next.safe=all(subject.safe,next.safe)
	return next,nil
}

type matchEncoding struct{node *ast.MatchExpression;subject term;target *types.Type;env bindings}

func(e *encoder)matchArm(arm ast.MatchArm,ctx matchEncoding)(verifiedMatchArm,error){
	local:=maps.Clone(ctx.env)
	condition,err:=e.pattern(arm.Pattern,ctx.subject.typ,ctx.subject.value,local)
	if err!=nil{return verifiedMatchArm{},err}
	guard,err:=e.matchGuard(arm.Guard,local)
	if err!=nil{return verifiedMatchArm{},err}
	value,err:=e.block(arm.Body,local,false,false)
	if err!=nil{return verifiedMatchArm{},err}
	value,err=e.widen(ctx.node,value,ctx.target)
	if err!=nil{return verifiedMatchArm{},err}
	return verifiedMatchArm{pattern:condition,guard:guard,body:value},nil
}

func(e *encoder)matchGuard(expr ast.Expression,env bindings)(term,error){
	if expr==nil{return term{"true","true",types.Bool},nil}
	// The expression encoder already rejects shared-state writes and
	// unsupported control transfers. A guard containing propagation
	// must not bypass the strict-expression continuation boundary.
	if hasPropagation(expr){return term{},unsupported(expr,"propagation in match guard")}
	guard,err:=e.expression(expr,env)
	if err!=nil{return term{},err}
	if !types.Equal(guard.typ,types.Bool){return term{},unsupported(expr,"match guard requires Bool")}
	return guard,nil
}

func(e *encoder)selectMatchArm(arm verifiedMatchArm,next term)term{
	take:=all(arm.pattern,arm.guard.value)
	value:=e.define(e.sort(next.typ),app("ite",take,arm.body.value,next.value))
	matchedSafety:=all(arm.guard.safe,app("ite",arm.guard.value,arm.body.safe,next.safe))
	safe:=e.define("Bool",app("ite",arm.pattern,matchedSafety,next.safe))
	return e.result(next.typ,value,safe)
}

func(e *encoder)tagPattern(p *ast.Pattern,t *types.Type,value string,env bindings)(string,error){
	switch p.Kind{
	case ast.NonePattern:
		if t.Kind()==types.None {return "true",nil}
		if t.Kind()==types.Option {return e.layouts[t.ID()].test(0,value),nil}
		return "false",nil
	case ast.OkPattern,ast.ErrPattern:
		if t.Kind()!=types.Result {return "false",nil}
		v:=0;if p.Kind==ast.ErrPattern {v=1}
		payload:=t.Arguments()[v]
		if payload.Kind()==types.Never {return "false",nil}
		l:=e.layouts[t.ID()]
		part,err:=e.pattern(p.Payload,payload,l.field(v,0,value),env);if err!=nil{return "",err}
		return all(l.test(v,value),part),nil
	case ast.SomePattern:
		if t.Kind()!=types.Option || t.Arguments()[0].Kind()==types.Never {return "false",nil}
		l:=e.layouts[t.ID()]
		part,err:=e.pattern(p.Payload,t.Arguments()[0],l.field(1,0,value),env)
		if err!=nil {return "",err}
		return all(l.test(1,value),part),nil
	default:return "",unsupported(p,"unsupported tagged pattern")
	}
}
