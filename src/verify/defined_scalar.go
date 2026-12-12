package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
	"strconv"
)

func definedScalar(t *types.Type) bool {
	if t.Kind()!=types.Defined {return false}
	base:=types.ScalarBase(t)
	return base.Kind()==types.Integer || base.Kind()==types.Boolean
}

func definedLiteral(node ast.Expression,t *types.Type)(term,bool){
	base:=types.ScalarBase(t)
	if base.Kind()==types.Integer{
		if v,ok:=literalfit.IntegerValue(node);ok && types.IntegerFitsBig(base,v){return term{numeral(v),"true",t},true}
	}
	if b,ok:=node.(*ast.Boolean);ok && base.Kind()==types.Boolean{return term{strconv.FormatBool(b.Value),"true",t},true}
	return term{},false
}

func (e *encoder) definedConversion(n *ast.CallExpression,target *types.Type,env bindings)(term,error){
	if len(n.Arguments)!=1{return term{},unsupported(n,"defined conversion arity")}
	v,err:=e.expression(n.Arguments[0],env);if err!=nil{return term{},err}
	if !definedScalar(v.typ)&&!definedScalar(target){return term{},unsupported(n,"unsupported defined conversion")}
	if !types.Equal(v.typ.DefinedBase(),target) && !types.Equal(target.DefinedBase(),v.typ){
		return term{},unsupported(n,"defined conversion requires immediate base")
	}
	if !types.Equal(types.ScalarBase(v.typ),types.ScalarBase(target)){return term{},unsupported(n,"defined scalar base mismatch")}
	return e.result(target,v.value,v.safe),nil
}

func(e *encoder) definedBinary(n *ast.InfixExpression,typ *types.Type,a,b term)(term,error){
	base:=types.ScalarBase(a.typ)
	nominal:=a.typ
	a.typ,b.typ=base,base
	switch n.Operator{
	case "==","!=","<","<=",">",">=":
		return e.compare(n,typ,a,b)
	case "+","-","*","/","%":
		if base.Kind()!=types.Integer||!types.Equal(typ,nominal){return term{},unsupported(n,"defined arithmetic result")}
		out:=e.arithmetic(n.Operator,base,a,b)
		out.typ=typ
		return out,nil
	default:
		return term{},unsupported(n,"defined scalar operator")
	}
}
