package bytecode

import "monkey-go/src/builtin"

// Stable in-memory operands for capability-free functions only.
// File, import, input, output and callbacks use separate support.
var valueBuiltinNames = func() []string {
	names := []string{"int", "float", "string", "type", "range", "some", "none", "ok", "err"}
	for fn := range builtin.StandardFunctions() {
		names = append(names, fn.Name)
	}
	return names
}()

func BuiltinOperand(name string) (uint32, bool) {
	for i, value := range valueBuiltinNames {
		if value == name {
			return uint32(i), true
		}
	}
	return 0, false
}
func BuiltinName(operand uint32) (string, bool) {
	if operand >= uint32(len(valueBuiltinNames)) {
		return "", false
	}
	return valueBuiltinNames[operand], true
}
