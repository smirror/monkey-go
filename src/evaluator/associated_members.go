package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func registerAssociated(node *ast.LetStatement,value object.Object,env *object.Environment)object.Object{
	if node.AssociatedLayout==nil||isEvaluationExit(value){return value}
	if !env.RegisterAssociated(node.AssociatedLayout,node.AssociatedName.Literal,value){return newError("invalid checked associated member registration")}
	return value
}
func evalAssociated(node *ast.FieldExpression,env *object.Environment)object.Object{
	if value,ok:=env.LookupAssociated(node.AssociatedLayout,node.Name.Literal);ok{return value}
	return newError("checked associated member %s is not available",node.Name.Literal)
}
