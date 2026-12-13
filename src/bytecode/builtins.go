package bytecode

// Stable in-memory operands for capability-free prelude values. File,
// import, input, output and callback execution require separate support.
var valueBuiltinNames=[...]string{"int","float","string","type","range","some","none","ok","err"}

func BuiltinOperand(name string)(uint32,bool){
	for i,value:=range valueBuiltinNames{if value==name{return uint32(i),true}}
	return 0,false
}
func BuiltinName(operand uint32)(string,bool){
	if operand>=uint32(len(valueBuiltinNames)){return "",false}
	return valueBuiltinNames[operand],true
}
