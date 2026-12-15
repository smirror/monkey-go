package compiler

import (
	"math"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/literalfit"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func(c *compiler) fixedLiteral(n *ast.FixedLiteral){
	c.constant(bytecode.Literal{Kind:n.Descriptor.Kind(),Descriptor:n.Descriptor,FixedInteger:n.Integer,Float:float64(n.Float)},n.Span())
}

func(c *compiler) emitConversion(target *types.Type,span token.Span){
	c.emit(bytecode.Convert, c.typeTarget(target), span)
}

func (c *compiler) typeTarget(target *types.Type) uint32 {
	for i, t := range c.program.TypeTargets {
		if types.Equal(t, target) {
			return uint32(i)
		}
	}
	i := uint32(len(c.program.TypeTargets))
	c.program.TypeTargets = append(c.program.TypeTargets, target)
	return i
}

// Fitting is based on the accepted contextual descriptor, never on an
// implicit runtime conversion of an already computed expression.
func(c *compiler) definedLiteral(node ast.Expression,t *types.Type)bool{
	base:=types.ScalarBase(t)
	switch node.(type){
	case *ast.Boolean:
		if !types.Equal(base,types.Bool){return false}
	case *ast.StringLiteral:
		if !types.Equal(base,types.Text){return false}
	default:
		if !literalfit.NumericLiteral(node)||!types.RuntimeNumeric(base){return false}
	}
	if !c.primitiveLiteral(node,base){c.fail(node,"could not materialize defined scalar literal");return true}
	c.wrapLiteral(t,node.Span())
	return true
}

func(c *compiler) wrapLiteral(t *types.Type,span token.Span){
	if t.Kind()!=types.Defined{return}
	c.wrapLiteral(t.DefinedBase(),span)
	c.emitConversion(t,span)
}

func(c *compiler) primitiveLiteral(node ast.Expression,t *types.Type)bool{
	if fitted:=literalfit.Materialize(node,t);fitted!=nil{
		switch n:=fitted.(type){
		case *ast.FixedLiteral:c.fixedLiteral(n);return true
		case *ast.IntegerLiteral:c.constant(bytecode.Literal{Kind:types.Integer,Integer:n.Value},node.Span());return true
		case *ast.FloatLiteral:c.constant(bytecode.Literal{Kind:types.Float,Float:n.Value},node.Span());return true
		}
	}
	if n,ok:=literalfit.IntegerValue(node);ok{
		if types.Equal(t,types.I64)&&n.IsInt64(){c.constant(bytecode.Literal{Kind:types.Integer,Integer:n.Int64()},node.Span());return true}
		if types.Equal(t,types.F64){
			f,_:=new(big.Float).SetInt(n).Float64()
			if p,ok:=node.(*ast.PrefixExpression);ok&&p.Operator=="-"&&n.Sign()==0{f=math.Copysign(0,-1)}
			c.constant(bytecode.Literal{Kind:types.Float,Float:f},node.Span());return true
		}
	}
	switch n:=node.(type){
	case *ast.FloatLiteral:
		c.constant(bytecode.Literal{Kind:types.Float,Float:n.Value},node.Span());return true
	case *ast.PrefixExpression:
		if f,ok:=n.Right.(*ast.FloatLiteral);ok&&n.Operator=="-"{
			c.constant(bytecode.Literal{Kind:types.Float,Float:-f.Value},node.Span());return true
		}
	case *ast.Boolean:
		c.constant(bytecode.Literal{Kind:types.Boolean,Bool:n.Value},node.Span());return true
	case *ast.StringLiteral:
		c.constant(bytecode.Literal{Kind:types.String,Text:n.Value},node.Span());return true
	}
	return false
}

func(c *compiler) conversionCall(n *ast.CallExpression)bool{
	target:=n.ConversionTarget
	if target==nil&&c.checked.Analysis.TypeCalls[n]{target=c.nodeType(n.Function)}
	if target==nil{
		if name,ok:=n.Function.(*ast.Identifier);ok{
			binding:=c.checked.Analysis.Bindings[c.checked.Analysis.References[name].Binding]
			if binding.Kind==semantic.BuiltinBinding{
				switch binding.Symbol.Name{case "int":target=types.I64;case "float":target=types.F64;case "string":target=types.Text}
			}
		}
	}
	if target==nil{return false}
	if len(n.Arguments) != 1 || !types.ConversionTarget(target) {
		c.fail(n, "unsupported compiled conversion")
		return true
	}
	c.expression(n.Arguments[0])
	c.emitConversion(target,n.Span())
	return true
}
