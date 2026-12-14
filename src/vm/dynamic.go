package vm

import(
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

type dynamicKey struct{
	layout,contract types.ID
	name string
}

func(m *machine) dynamicOperation(inst bytecode.Instruction)*object.Error{
	switch inst.Op{
	case bytecode.DynamicPack:return m.packDynamic(inst.Arg)
	case bytecode.DynamicResolve:return m.resolveDynamic(inst.Arg)
	default:return m.matchOperation(inst)
	}
}

func(m *machine) packDynamic(index uint32)*object.Error{
	plan:=m.program.DynamicPacks[index]
	methods:=plan.Contract.Methods()
	args,failure:=m.take(uint32(len(methods)+1))
	if failure!=nil{return failure}
	packed,ok:=object.NewDynamicValue(plan.Contract,args[0])
	if !ok || !types.Equal(packed.Layout(),plan.Layout){return invalid("dynamic receiver layout mismatch")}
	if failure:=m.installDynamicMethods(plan,methods,args[1:]);failure!=nil{return failure}
	return m.push(packed)
}

func(m *machine) installDynamicMethods(plan bytecode.DynamicPackPlan,methods []types.Requirement,values []object.Object)*object.Error{
	staged:=make(map[dynamicKey]*compiledClosure,len(methods))
	for i,method:=range methods{
		fn,ok:=values[i].(*compiledClosure)
		if !ok{return invalid("invalid dynamic witness closure")}
		if !m.validCallbackClosure(fn){return invalid("invalid dynamic witness closure")}
		if int(m.program.Functions[fn.index].Arity)!=len(method.Signature.Parameters())+1{return invalid("dynamic witness arity mismatch")}
		key:=dynamicKey{plan.Layout.ID(),plan.Contract.ID(),method.Name}
		staged[key]=fn
	}
	if m.dynamicMethods==nil{m.dynamicMethods=make(map[dynamicKey]*compiledClosure)}
	for key,fn:=range staged{m.dynamicMethods[key]=fn}
	return nil
}

func(m *machine) resolveDynamic(index uint32)*object.Error{
	plan:=m.program.DynamicCalls[index]
	args,failure:=m.take(1)
	if failure!=nil{return failure}
	value,ok:=args[0].(*object.DynamicValue)
	if !ok || !value.Contract().Includes(plan.Contract){return invalid("dynamic receiver contract mismatch")}
	key:=dynamicKey{value.Layout().ID(),value.Contract().ID(),plan.Name}
	fn:=m.dynamicMethods[key]
	if fn==nil{return invalid("checked dynamic witness not installed")}
	if failure:=m.push(fn);failure!=nil{return failure}
	return m.push(value.Value())
}
