package evaluator

import "testing"

func TestTypeAliasRequiresCheckedExecution(t *testing.T) {
	checkOperatorError(t, "type Id=i64;", "type declarations require static checking")
}
