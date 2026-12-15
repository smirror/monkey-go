package compiler

import (
	"slices"

	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) collectionMember(node *ast.CallExpression)bool{
	field,ok:=node.Function.(*ast.FieldExpression)
	if !ok {return false}
	if !c.intrinsicCollectionSite(node,field) {return false}
	receiver := c.nodeType(field.Left)
	name:=field.Name.Literal
	if !collectionReceiver(name, receiver) { return false }
	operand,ok:=bytecode.MemberCallOperand(name,uint32(len(node.Arguments))+1)
	if !ok {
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
	"first":{types.Array},
	"last":{types.Array},
	"rest":{types.Array},
	"reverse":{types.Array},
	"sort":{types.Array},
	"andThen":{types.Result},
	"orElse":{types.Result},
	"contains":{types.String},
	"startsWith":{types.String},
	"endsWith":{types.String},
	"split":{types.String},
	"replace":{types.String},
	"trim":{types.String},
	"lower":{types.String},
	"upper":{types.String},
	"isSome":{types.None,types.Option},
	"unwrapOr":{types.None,types.Option,types.Result},
	"isOk":{types.Result},
	"errorValue":{types.Result},
	"next":{types.Stream},
	"close":{types.Stream},
	"take":{types.Iterator,types.Stream},
	"collect":{types.Iterator,types.Stream},
	"map":{types.Array,types.Matrix,types.Tensor,types.Iterator,types.Stream},
	"filter":{types.Array,types.Iterator,types.Stream},
	"entries":{types.HashMap},
	"keys":{types.HashMap},
	"values":{types.HashMap},
	"len":{types.Array,types.HashMap,types.Tuple,types.String},
	"get":{types.Array,types.Matrix,types.Tensor,types.HashMap,types.Tuple,types.String},
	"shape":{types.Array,types.Matrix,types.Tensor},
	"rank":{types.Array,types.Matrix,types.Tensor},
	"size":{types.Array,types.Matrix,types.Tensor},
	"transpose":{types.Array,types.Matrix,types.Tensor},
	"sliceAxis":{types.Array,types.Matrix,types.Tensor},
	"flatten":{types.Array,types.Matrix,types.Tensor},
	"toArray":{types.Matrix},
	"toMatrix":{types.Array},
}

func collectionReceiver(name string, receiver *types.Type) bool {
	allowed := collectionReceivers[name]
	if receiver.Kind() != types.Union {
		return slices.Contains(allowed, receiver.Kind())
	}
	// The checker normalizes unions. Every alternative must implement this intrinsic.
	for _, member := range receiver.Arguments() {
		if !slices.Contains(allowed, member.Kind()) {
			return false
		}
	}
	return true
}
