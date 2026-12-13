package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"monkey-go/src/token"
)

// A receiver template can mix distinct direct binders with closed
// arguments. Nested open patterns and unused/repeated binders are rejected.
func(c *checker) validateGenericReceiver(layout *types.Type,vars []*types.Type,span token.Span)bool{
	if len(vars)==0{
		if types.Concrete(layout){return true}
		c.errorAt(span,"receiver type parameters must be declared before the receiver");return false
	}
	args:=layout.Arguments()
	if layout.NominalIdentity()==""||len(args)<len(vars){
		c.errorAt(span,"generic receiver must bind its declared type parameters")
		return false
	}
	remaining:=make(map[types.ID]bool,len(vars))
	for _,v:=range vars{remaining[v.ID()]=true}
	for _,arg:=range args{
		if types.Concrete(arg){continue}
		if arg.Kind()!=types.Variable||!remaining[arg.ID()]{
			c.errorAt(span,"generic receiver requires distinct direct parameters or closed arguments")
			return false
		}
		delete(remaining,arg.ID())
	}
	if len(remaining)!=0{c.errorAt(span,"generic receiver has unused parameters");return false}
	return true
}

func(c *checker) methodConflict(layout *types.Type,name string)bool{
	for key,id:=range c.methods{
		if key.name==name&&types.ReceiverTemplatesOverlap(layout,types.MethodReceiver(c.solver.Resolve(c.bindings[id]))){return true}
	}
	for _,ns:=range c.moduleImports{
		for _,m:=range ns.PublicModuleMembers().Methods{
			if m.Name==name&&types.ReceiverTemplatesOverlap(layout,m.Receiver){return true}
		}
	}
	return false
}

func(c *checker) lookupMethod(receiver *types.Type,name string)(semantic.BindingID,types.ModuleMethod){
	for _,key:=range []methodKey{{receiver.ID(),name},{receiver.NominalIdentity(),name}}{
		if key.receiver==""{continue}
		if id:=c.methods[key];id!=0{
			if _,matches:=types.ReceiverArguments(types.MethodReceiver(c.solver.Resolve(c.bindings[id])),receiver);matches{return id,types.ModuleMethod{}}
		}
		if m,ok:=findImportedMethod(c.moduleImports,key);ok{
			if _,matches:=types.ReceiverArguments(m.Receiver,receiver);matches{return 0,m}
		}
	}
	return 0,types.ModuleMethod{}
}

func(c *checker) genericMethodDeclaration(node *ast.MethodStatement,contract *types.Type)*types.Type{
	fn:=node.Function
	if !c.validMethodHeader(node){return nil}
	outer:=maps.Clone(c.bindings)
	restore:=c.enterTypeParameterScope();defer restore()
	all:=append(append([]*ast.TypeExpression(nil),node.ReceiverParameters...),fn.TypeParameters...)
	vars:=c.declareTypeParameters(all)
	if len(vars)!=len(all){return nil}
	layout:=c.annotation(node.Receiver)
	if !c.validMethodOwner(layout,node.Receiver.Span(),"method"){return nil}
	if !c.validateGenericReceiver(layout,vars[:len(node.ReceiverParameters)],node.Receiver.Span()){return nil}
	if c.methodConflict(layout,node.Name.Literal){
		c.errorAt(node.Name.Span,"duplicate method or overlapping generic receiver %s",node.Name.Literal);return nil
	}
	if _,_,exists:=layout.FieldIndex(node.Name.Literal);exists{
		c.errorAt(node.Name.Span,"method %s conflicts with field",node.Name.Literal);return nil
	}
	var expected *types.Type
	if contract!=nil{
		if len(fn.TypeParameters)!=0{c.errorAt(node.Span(),"interface implementation cannot declare method type parameters");return nil}
		expected=functionType(append([]types.Parameter{{Type:layout}},contract.Parameters()...),contract.Arguments()[0])
		if len(fn.Parameters)!=len(expected.Parameters()){c.errorAt(node.Span(),"method has wrong parameter count");return nil}
	}
	shape:=c.shape(fn,expected)
	shape.params[0].Type=layout
	provisional:=functionType(shape.params,shape.result)
	poly:=c.quantify(all,vars,provisional)
	if poly==nil{return nil}
	id:=c.binding(node.Binding)
	c.methods=maps.Clone(c.methods)
	c.methods[methodKey{types.MethodReceiverKey(layout),node.Name.Literal}]=id
	c.bind(node.Binding,poly)
	if c.activeGenericCalls==nil{c.activeGenericCalls=make(map[semantic.BindingID]scheme)}
	c.activeGenericCalls[id]=schemeFromQuantified(poly)
	defer delete(c.activeGenericCalls,id)
	checked:=c.functionBody(fn,shape)
	if checked==nil||!c.checkInferredGenericSignature(fn,checked)||!c.noRigidEscape(fn,outer,variableIDs(vars)){return nil}
	if expected!=nil&&!types.Equal(checked,expected){
		c.errorAt(node.Span(),"method has %s, expected %s",Display(checked),Display(expected));return nil
	}
	poly=c.quantify(all,vars,checked)
	if poly==nil{return nil}
	c.bind(node.Binding,poly)
	c.result.functionTemplates[fn]=poly
	c.note(fn,poly)
	return types.UnitType
}

func(c *checker) methodInstance(poly,receiver *types.Type,index *ast.IndexExpression,id semantic.BindingID,node *ast.CallExpression)*types.Type{
	body:=poly.Arguments()[0]
	sub,ok:=types.ReceiverArguments(types.MethodReceiver(poly),receiver)
	if !ok{c.errorAt(node.Span(),"generic method receiver mismatch");return nil}
	recursive:=false
	if id!=0{_,recursive=c.activeGenericCalls[id]}
	var locals []*types.Type
	for _,v:=range poly.BoundVariables(){if sub[v.ID()]==nil{locals=append(locals,v)}}
	if index!=nil{
		if len(index.TypeArguments)!=len(locals)||len(locals)==0{
			c.errorAt(index.Span(),"wrong number of method type arguments: got %d, want %d",len(index.TypeArguments),len(locals));return nil
		}
		for i,v:=range locals{
			typ:=c.annotation(index.TypeArguments[i]);if typ==nil{return nil};sub[v.ID()]=typ
		}
	}else{
		for _,v:=range locals{
			if recursive{sub[v.ID()]=v}else{sub[v.ID()]=types.FreshVariable()}
		}
	}
	if recursive&&!preservesInstantiation(sub){
		c.errorAt(node.Span(),"recursive method calls must preserve the current type arguments");return nil
	}
	vars:=make(map[types.ID]*types.Type)
	for _,v:=range poly.BoundVariables(){vars[v.ID()]=v}
	c.addConstraintObligations(vars,sub,node.Span())
	return types.Substitute(body,sub)
}

func(c *checker) importedMethodCall(node *ast.CallExpression,field *ast.FieldExpression,receiver *types.Type,m types.ModuleMethod,index *ast.IndexExpression,ret *returns)*types.Type{
	var full *types.Type
	if m.Signature.Kind()==types.Quantified{
		full=c.methodInstance(m.Signature,receiver,index,0,node)
	}else{
		if index!=nil{c.errorAt(index.Span(),"explicit type arguments require a generic method");return nil}
		full=functionType(append([]types.Parameter{{Type:receiver}},m.Signature.Parameters()...),m.Signature.Arguments()[0])
	}
	if full==nil{return nil}
	c.result.Analysis.ImportedMethodCalls[node]=m
	return c.finishMethodCall(node,field,index,full,ret)
}
