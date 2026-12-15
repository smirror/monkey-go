package compiler

import(
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// ModuleSource carries the exact immutable checked snapshot, never a path
// that the VM may independently open or recheck.
type ModuleSource struct{
	Layout *types.Type
	Checked *typecheck.Result
}

type compiledModule struct{
	index uint32
	source ModuleSource
	slots map[semantic.BindingID]uint32
	methods map[semantic.BindingID]uint32
	templates map[semantic.BindingID]genericTemplate
	exports map[string]semantic.BindingID
}

type moduleWitness struct{
	unit types.ID
	witness semantic.ConstraintWitness
}

func(c *compiler) compileModules(sources []ModuleSource){
	if len(sources)==0{return}
	if c.modules==nil{c.modules=make(map[types.ID]*compiledModule)}
	for _,source:=range sources{
		if c.failure!=nil{return}
		if !source.Layout.IsModuleNamespace() || !acceptedAnalysis(source.Checked){
			c.fail(c.checked.Analysis.Program,"invalid checked module snapshot")
			return
		}
		if c.modules[source.Layout.ID()]!=nil{continue}
		c.compileModule(source)
	}
}

type compilerScope struct{
	checked *typecheck.Result
	slots map[semantic.BindingID]uint32
	methods map[semantic.BindingID]uint32
	templates map[semantic.BindingID]genericTemplate
	loops map[semantic.LoopID]*compiledLoop
	nextLoop uint32
}

func(c *compiler) saveScope()compilerScope{
	return compilerScope{c.checked,c.slots,c.methodSlots,c.genericTemplates,c.loops,c.nextLoop}
}

func(c *compiler) restoreScope(scope compilerScope){
	c.checked,c.slots,c.methodSlots,c.genericTemplates=scope.checked,scope.slots,scope.methods,scope.templates
	c.loops,c.nextLoop=scope.loops,scope.nextLoop
	c.moduleID=""
	c.entryMethods,c.entryTemplates=nil,nil
}

func(c *compiler) compileModule(source ModuleSource){
	if len(c.program.Modules)>=bytecode.MaxSlots{c.fail(c.checked.Analysis.Program,"module table limit exceeded");return}
	scope:=c.saveScope()
	defer c.restoreScope(scope)
	c.entryMethods,c.entryTemplates=scope.methods,scope.templates
	c.checked=source.Checked
	c.moduleID=source.Layout.ID()
	unit:=&compiledModule{index:uint32(len(c.program.Modules)),source:source,
		slots:make(map[semantic.BindingID]uint32),methods:make(map[semantic.BindingID]uint32),
		templates:make(map[semantic.BindingID]genericTemplate),exports:make(map[string]semantic.BindingID)}
	c.modules[c.moduleID]=unit
	c.slots,c.methodSlots,c.genericTemplates=unit.slots,unit.methods,unit.templates
	c.loops,c.nextLoop=nil,0
	for _,w:=range source.Checked.Analysis.ConstraintWitnesses{
		c.moduleWitnesses=append(c.moduleWitnesses,moduleWitness{unit:c.moduleID,witness:w})
	}
	c.emitModuleBody(unit)
}

func(c *compiler) emitModuleBody(unit *compiledModule){
	program:=unit.source.Checked.Analysis.Program
	skip:=c.emit(bytecode.Jump,0,program.Span())
	plan:=bytecode.ModulePlan{Layout:unit.source.Layout,Entry:uint32(len(c.instructions)),FirstSlot:c.program.Slots}
	c.program.Modules=append(c.program.Modules,plan)
	c.statements(program.Statements)
	c.emit(bytecode.ModuleFinish,unit.index,program.Span())
	c.patch(skip)
	plan.End,plan.EndSlot=uint32(len(c.instructions)),c.program.Slots
	c.program.Modules[unit.index]=plan
}

func(c *compiler) moduleImport(node *ast.CallExpression){
	layout:=c.nodeType(node)
	unit:=c.modules[layout.ID()]
	if unit==nil || !layout.IsModuleNamespace(){
		c.fail(node,"compiled import requires a checked module snapshot")
		return
	}
	if len(node.Arguments)!=1{c.fail(node,"invalid checked import arity");return}
	if _,ok:=node.Arguments[0].(*ast.StringLiteral);!ok{c.fail(node,"checked import requires literal path");return}
	c.emit(bytecode.ModuleImport,unit.index,node.Span())
}

func(c *compiler) moduleExportTuple(node *ast.TupleLiteral){
	unit:=c.modules[c.moduleID]
	if unit==nil{c.fail(node,"module export tuple requires a checked module snapshot");return}
	fields:=unit.source.Layout.Fields()
	count:=0
	for _,value:=range node.Elements{
		if c.moduleTypeExport(value){continue}
		if count>=len(fields){c.fail(node,"invalid module export layout");return}
		c.moduleExportValue(unit,fields[count],value)
		count++
	}
	if count!=len(fields){c.fail(node,"invalid module export layout");return}
	if count==0{c.constant(bytecode.Literal{Kind:types.Unit},node.Span());return}
	c.emit(bytecode.Tuple,uint32(count),node.Span())
}

func(c *compiler) moduleTypeExport(value ast.Expression)bool{
	name,ok:=value.(*ast.Identifier)
	return ok && c.checked.Analysis.TypeExports[name]
}

func(c *compiler) moduleExportValue(unit *compiledModule,field types.Field,value ast.Expression){
	if name,ok:=value.(*ast.Identifier);ok{
		id:=c.checked.Analysis.References[name].Binding
		unit.exports[field.Name]=id
		if field.Type.Kind()==types.Quantified{
			if template:=unit.templates[id];template.fn==nil{
				c.fail(name,"compiled generic export requires a named template")
				return
			}
			if slot,ok:=c.slot(name);ok{c.emit(bytecode.Load,slot,name.Span())}
			return
		}
	}
	c.expression(value)
}

func(c *compiler) importedMethodTarget(method types.ModuleMethod)(callableTarget,bool){
	for _,unit:=range c.modules{
		if target,ok:=unit.methodTarget(method);ok{return target,true}
	}
	return callableTarget{},false
}

func(unit *compiledModule) methodTarget(method types.ModuleMethod)(callableTarget,bool){
	analysis:=unit.source.Checked.Analysis
	for id,slot:=range unit.methods{
		if analysis.Bindings[id].MethodName!=method.Name{continue}
		full:=analysis.BindingTypes[id]
		if !types.Equal(types.MethodReceiver(full),method.Receiver){continue}
		if !matchingMethodSignature(full,method.Signature){continue}
		return callableTarget{slot:slot,op:bytecode.LoadRootMethod,template:unit.templates[id]},true
	}
	return callableTarget{},false
}

func matchingMethodSignature(full,bound *types.Type)bool{
	if full.Kind()==types.Quantified{return types.Equal(full,bound)}
	if full.Kind()!=types.Function{return false}
	params:=full.Parameters()
	if len(params)==0{return false}
	sig,err:=types.Callable(params[1:],full.Arguments()[0])
	return err==nil && types.Equal(sig,bound)
}
