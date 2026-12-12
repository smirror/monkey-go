package typecheck

import "monkey-go/src/types"

func (c *checker) iteratorBuiltin(call *builtinInvocation) *types.Type {
	receiver:=c.builtinArg(call,0,nil)
	if call.name=="iter" {
		switch receiver.Kind(){
		case types.Array:return construct(types.Iterator,receiver.Arguments()[0])
		case types.Range:return construct(types.Iterator,types.I64)
		default:c.errorAt(call.node.Span(),"iter requires Array or Range");return nil
		}
	}
	if receiver.Kind()!=types.Iterator {
		c.errorAt(call.node.Span(),"%s requires Iterator",call.name)
		return nil
	}
	if call.name=="take" {
		c.builtinArg(call,1,types.I64)
		return receiver
	}
	return construct(types.Array,receiver.Arguments()[0])
}

func(c *checker) filterCollection(call *builtinInvocation)*types.Type{
	value:=c.builtinArg(call,0,nil)
	switch value.Kind(){
	case types.Array,types.Iterator:
		c.callbackResult(call,[]*types.Type{value.Arguments()[0]},types.Bool)
		return value
	default:
		c.errorAt(call.node.Span(),"filter requires Array or Iterator")
		return nil
	}
}
