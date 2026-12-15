package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) collectionMember(node *ast.CallExpression)bool{
	field,ok:=node.Function.(*ast.FieldExpression)
	if !ok {return false}
	if !c.intrinsicCollectionSite(node,field) {return false}
	kind:=c.nodeType(field.Left).Kind()
	operand,spec,ok:=bytecode.CollectionMemberOperand(field.Name.Literal)
	if !ok {return false}
	if !collectionReceiver(spec.Name,kind) {return false}
	if uint32(len(node.Arguments))+1!=spec.Arity {
		c.fail(node,"invalid compiled collection member arity")
		return true
	}
	c.expression(field.Left)
	for _,arg:=range node.Arguments {c.expression(arg)}
	c.emit(bytecode.CollectionMember,operand,node.Span())
	return true
}

func (c *compiler) intrinsicCollectionSite(node *ast.CallExpression,field *ast.FieldExpression)bool{
	analysis:=c.checked.Analysis
	if analysis.TypeMembers[field] || analysis.MethodCalls[node]!=0 {return false}
	return analysis.ConstraintCalls[node]==nil && analysis.ImportedMethodCalls[node].Receiver==nil
}

var collectionReceivers=map[string][]types.Kind{
	"iter":{types.Array,types.Range},
	"push":{types.Array},
	"isSome":{types.None,types.Option},
	"unwrapOr":{types.None,types.Option,types.Result},
	"isOk":{types.Result},
	"errorValue":{types.Result},
	"next":{types.Stream},
	"close":{types.Stream},
	"take":{types.Iterator,types.Stream},
	"collect":{types.Iterator,types.Stream},
	"map":{types.Array,types.Iterator,types.Stream},
	"filter":{types.Array,types.Iterator,types.Stream},
	"entries":{types.HashMap},
	"keys":{types.HashMap},
	"values":{types.HashMap},
	"len":{types.Array,types.HashMap,types.Tuple,types.String},
	"get":{types.Array,types.HashMap,types.Tuple,types.String},
}

func collectionReceiver(name string,kind types.Kind)bool{
	for _,allowed:=range collectionReceivers[name]{if kind==allowed{return true}}
	return false
}
