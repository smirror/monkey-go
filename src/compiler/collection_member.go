package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) collectionMember(node *ast.CallExpression)bool{
	field,ok:=node.Function.(*ast.FieldExpression)
	if !ok || c.checked.Analysis.TypeMembers[field] {return false}
	if c.checked.Analysis.MethodCalls[node]!=0 || c.checked.Analysis.ConstraintCalls[node]!=nil || c.checked.Analysis.ImportedMethodCalls[node].Receiver!=nil {return false}
	kind:=c.nodeType(field.Left).Kind()
	operand,spec,ok:=bytecode.CollectionMemberOperand(field.Name.Literal)
	if !ok || !collectionReceiver(spec.Name,kind) {return false}
	if uint32(len(node.Arguments))+1!=spec.Arity {
		c.fail(node,"invalid compiled collection member arity")
		return true
	}
	c.expression(field.Left)
	for _,arg:=range node.Arguments {c.expression(arg)}
	c.emit(bytecode.CollectionMember,operand,node.Span())
	return true
}

func collectionReceiver(name string,kind types.Kind)bool{
	switch name {
	case "iter":return kind==types.Array || kind==types.Range
	case "take","collect":return kind==types.Iterator
	case "map","filter":return kind==types.Iterator || kind==types.Array
	case "entries","keys","values":return kind==types.HashMap
	case "len","get":return kind==types.Array || kind==types.HashMap || kind==types.Tuple || kind==types.String
	default:return false
	}
}
