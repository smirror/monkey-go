package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// An alias template is immutable checked metadata. It introduces no nominal
// identity; applications substitute the target's rigid variables directly.
type aliasTemplate struct {
	params []*types.Type
	target *types.Type
}

func (c *checker) genericAliasDeclaration(node *ast.TypeAliasStatement) *types.Type {
	if node.Token.Literal != "alias" {
		c.errorAt(node.Span(),"generic independent types are not supported")
		return nil
	}
	for _,param:=range node.TypeParameters {
		if param.Token.Literal==node.Name.Literal {
			c.errorAt(param.Span(),"type parameter cannot shadow its alias name")
			return nil
		}
	}
	restore:=c.enterTypeParameterScope()
	defer restore()
	before:=len(c.result.Diagnostics)
	params:=c.nominalParameters(node.TypeParameters)
	if len(params)!=len(node.TypeParameters) {return nil}
	target:=c.annotation(node.Target)
	if target==nil || len(c.result.Diagnostics)!=before {return nil}
	allowed:=make(map[types.ID]bool,len(params))
	for _,param:=range params {allowed[param.ID()]=true}
	for id:=range types.FreeVariables(target) {
		if !allowed[id] {
			c.errorAt(node.Target.Span(),"alias contains an undeclared type parameter")
			return nil
		}
	}
	if !withinAliasBudget(target,nil) {
		c.errorAt(node.Span(),"generic alias expansion exceeds size or depth limit")
		return nil
	}
	c.genericAliases[node.Name.Literal]=aliasTemplate{params:params,target:target}
	return types.UnitType
}

func (c *checker) applyAlias(node *ast.TypeExpression, alias aliasTemplate) *types.Type {
	if len(node.Arguments)!=len(alias.params) {
		c.errorAt(node.Span(),"invalid type arguments for %s: expected %d",node.Token.Literal,len(alias.params))
		return nil
	}
	args:=c.annotationArguments(node.Arguments)
	replacements:=make(map[types.ID]*types.Type,len(args))
	for i,arg:=range args {
		if arg==nil {return nil}
		replacements[alias.params[i].ID()]=arg
	}
	if !withinAliasBudget(alias.target,replacements) {
		c.errorAt(node.Span(),"generic alias expansion exceeds size or depth limit")
		return nil
	}
	out:=types.Substitute(alias.target,replacements)
	if out==nil || !validHashKeys(out) {
		c.errorAt(node.Span(),"invalid generic alias application")
		return nil
	}
	return out
}

// Count expanded descriptor occurrences without expanding nominal layouts.
// The latter already have independent recursive-type validation. Simultaneous
// substitution must not recursively substitute a caller's argument again.
func withinAliasBudget(target *types.Type, replacements map[types.ID]*types.Type) bool {
	budget:=4096
	var visit func(*types.Type,int,bool)bool
	visit=func(t *types.Type,depth int,substitute bool)bool {
		budget--
		if t==nil || budget<0 || depth>128 {return false}
		if substitute && t.Kind()==types.Variable {
			if arg:=replacements[t.ID()];arg!=nil {return visit(arg,depth+1,false)}
		}
		for _,arg:=range t.Arguments() {if !visit(arg,depth+1,substitute){return false}}
		for _,param:=range t.Parameters() {if !visit(param.Type,depth+1,substitute){return false}}
		return true
	}
	return visit(target,0,true)
}
