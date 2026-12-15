package compiler

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

type queuedFunction struct{
	checked *typecheck.Result
	moduleID types.ID
	node ast.Node
	frame semantic.FrameID
	params []*ast.Identifier
	captures []semantic.BindingID
	body *ast.BlockStatement
	expr ast.Expression
	substitution map[types.ID]*types.Type
}

func(c *compiler) functionValue(fn *ast.FunctionLiteral){
	typ:=c.nodeType(fn)
	if poly:=c.checked.FunctionTemplate(fn);poly.Kind()==types.Quantified{
		c.declareGenericTemplate(fn,fn,0)
		if typ.Kind()==types.Function{c.resolveGeneric(types.Substitute(poly,c.substitution),typ,fn)}
		return
	}
	if typ.Kind()!=types.Function||!types.Concrete(typ)||len(fn.TypeParameters)!=0{
		c.fail(fn,"unsupported compiled expression: function requires a monomorphic signature");return
	}
	c.queueFunction(queuedFunction{node:fn,frame:c.checked.Analysis.Functions[fn],params:fn.Parameters,body:fn.Body}, typ)
}

func (c *compiler) queueFunction(q queuedFunction, signature *types.Type) {
	frame:=c.checked.Analysis.Frames[q.frame]
	if frame==nil||len(c.queued)>=bytecode.MaxSlots{c.fail(q.node,"invalid or excessive function frames");return}
	q.captures=slices.Sorted(maps.Keys(frame.Captures))
	q.substitution=c.substitution
	q.checked=c.checked
	q.moduleID=c.moduleID
	sources:=make([]uint32,0,len(q.captures))
	for _,id:=range q.captures{
		slot,ok:=c.slots[id]
		if !ok{c.fail(q.node,"captured binding is not available in parent frame");return}
		sources=append(sources,slot)
	}
	var modes []bool
	for _,p:=range q.params{if p.ByName{modes=make([]bool,len(q.params));break}}
	for i:=range modes{modes[i]=q.params[i].ByName}
	index:=uint32(len(c.queued))
	c.queued=append(c.queued,q)
	c.program.Functions=append(c.program.Functions,bytecode.Function{
		Signature: signature,Display:c.functionDisplay(q),
		Arity:uint32(len(q.params)),Captures:sources,ByName:modes,Thunk:q.expr!=nil,
	})
	c.emit(bytecode.MakeClosure,index,q.node.Span())
}

func (c *compiler) functionDisplay(q queuedFunction) string {
	fn, ok := q.node.(*ast.FunctionLiteral)
	if !ok || q.expr != nil {
		return ""
	}
	return c.checked.FunctionDisplay(fn)
}

// Queue bodies instead of embedding nested regions. All function regions
// are disjoint, and the root skips them while retaining its result.
func(c *compiler) compileQueued(){
	rootSlots,rootCount,rootLoops,rootNext:=c.slots,c.program.Slots,c.loops,c.nextLoop
	rootChecked:=c.checked
	rootMethods,rootTemplates:=c.methodSlots,c.genericTemplates
	c.entrySlots=rootSlots
	c.entryMethods,c.entryTemplates=rootMethods,rootTemplates
	for i:=c.queuedStart;i<len(c.queued)&&c.failure==nil;i++{
 		q:=c.queued[i]
		c.checked=q.checked
		c.selectQueuedModule(q.moduleID)
		c.substitution=q.substitution
		skip:=c.emit(bytecode.Jump,0,q.node.Span())
		c.program.Functions[i].Entry=uint32(len(c.instructions))
		c.frame=q.frame;c.slots=make(map[semantic.BindingID]uint32)
		c.program.Slots=0;c.loops=nil;c.nextLoop=0
		c.compileQueuedBody(q)
		c.emit(bytecode.Return,0,q.node.Span())
		c.program.Functions[i].End=uint32(len(c.instructions))
		c.program.Functions[i].Slots=c.program.Slots
		c.patch(skip)
	}
 	c.substitution=nil
	c.checked=rootChecked
	c.moduleID=""
	c.methodSlots,c.genericTemplates=rootMethods,rootTemplates
	c.entrySlots=nil
	c.entryMethods,c.entryTemplates=nil,nil
	c.frame=0;c.slots,c.program.Slots,c.loops,c.nextLoop=rootSlots,rootCount,rootLoops,rootNext
}

func(c *compiler) callValue(n *ast.CallExpression){
	if c.constructorCall(n) {return}
	if c.methodCall(n) {return}
	if c.sequenceCall(n) || c.collectionMember(n) || c.directBuiltinCall(n) {return}
	c.callCheckedValue(n)
}

func(c *compiler) directBuiltinCall(n *ast.CallExpression)bool{
	if name,ok:=n.Function.(*ast.Identifier);ok{
		b:=c.checked.Analysis.Bindings[c.checked.Analysis.References[name].Binding]
		if b.Kind==semantic.BuiltinBinding {
			switch b.Symbol.Name {
			case "import":
				c.moduleImport(n);return true
			case "range":
				c.rangeCall(n); return true
			case "print", "args", "input", "input_stream", "read_file", "write_file":
				c.sessionBuiltinCall(n,b.Symbol.Name); return true
			}
		}
	}
	return false
}

func(c *compiler) callCheckedValue(n *ast.CallExpression){
	typ:=c.nodeType(n.Function)
	if typ.Kind()!=types.Function||!types.Concrete(typ){c.fail(n,"compiled call requires a checked monomorphic callable");return}
	params:=typ.Parameters()
	if len(params)!=len(n.Arguments){c.fail(n,"invalid compiled call arity");return}
	info:=c.checked.Analysis.Calls[n]
	if len(info.Arguments)!=len(params){c.fail(n,"missing checked call arguments");return}
	c.expression(n.Function)
	for i,arg:=range n.Arguments{
		if !params[i].ByName{c.expression(arg);continue}
		frame:=info.Arguments[i].Frame
		f:=c.checked.Analysis.Frames[frame]
		if f==nil||(f.Kind!=semantic.DeferredFrame&&f.Kind!=semantic.CandidateFrame){c.fail(arg,"missing delayed argument frame");return}
		c.queueFunction(queuedFunction{node:arg,frame:frame,expr:arg}, nil)
	}
	pc:=c.emit(bytecode.CallValue,uint32(len(params)),n.Span())
	name:="<anonymous>"
	callee:=n.Function
	if index,ok:=callee.(*ast.IndexExpression);ok&&c.checked.Analysis.TypeApplications[index]{callee=index.Left}
	if identifier,ok:=callee.(*ast.Identifier);ok{name=identifier.Value}
	if c.program.CallNames==nil{c.program.CallNames=make(map[int]string)}
	c.program.CallNames[pc]=name
}

