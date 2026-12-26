package evaluator

import "testing"

func TestIndependentTypeRequiresCheckedExecution(t *testing.T) {
	checkOperatorError(t, "type Id i64;", "type declarations require static checking")
}
