package evaluator

import "testing"

func TestInputRequiresExplicitStream(t *testing.T) {
	testBooleanObject(t, evalOperatorInput(t, "input() == err(\"input_unavailable\")"), true)
}
