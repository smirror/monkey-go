package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalSequenceWiden(node *ast.SequenceWidenExpression,env *object.Environment)object.Object{
	value:=eval(node.Value,env)
	if isEvaluationExit(value){return value}
	switch v:=value.(type){
	case *object.Array:
		t,ok:=v.ToTensor()
		if !ok{return newError("invalid array tensor backing")}
		return t
	case *object.Matrix:
		return v.ToTensor()
	case *object.Tensor:
		return v
	default:
		return newError("cannot widen non-sequence to Tensor")
	}
}
