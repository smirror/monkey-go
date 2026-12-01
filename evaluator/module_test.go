package evaluator

import "testing"

func TestModuleImportWithoutSessionGrant(t *testing.T) {
	checkOperatorError(t, "import(\"lib.mk\")", "module loading is disabled")
	testIntegerObject(t, evalOperatorInput(t, "let import = fn(x) { x }; import(42)"), 42)
}
