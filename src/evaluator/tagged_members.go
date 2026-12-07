package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func visibleValue(name *ast.Identifier,env *object.Environment) bool {
	if _,ok:=env.GetSymbol(name.Symbol());ok {return true}
	_,ok:=env.LookupBuiltin(name.Value)
	return ok
}

// In unchecked execution, only bare builtin tag qualifiers are available.
// A visible value retains ordinary member resolution.
func uncheckedTaggedMember(field *ast.FieldExpression,env *object.Environment) string {
	name,args:=ast.MemberTypeQualifier(field)
	if name==nil || len(args)!=0 || visibleValue(name,env) {return ""}
	return ast.TaggedConstructor(field)
}

func evalTagConstructor(tag string,args []ast.Expression,env *object.Environment) object.Object {
	fn,ok:=builtins[tag]
	if !ok {return newError("invalid checked tag constructor")}
	values:=evalArguments(args,nil,env)
	if len(values)==1 && isEvaluationExit(values[0]) {return values[0]}
	return fn.Fn(values...)
}
