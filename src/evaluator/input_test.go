package evaluator

import "testing"

func TestInputRequiresExplicitStream(t *testing.T) {
	testBooleanObject(t, evalOperatorInput(t, "input() == err(\"input_unavailable\")"), true)
}

func TestStreamUseRequiresInputBeforeCallback(t *testing.T) {
	testBooleanObject(t, evalOperatorInput(t, `input_stream().use(fn(s){1/0}) == err("input_unavailable")`), true)
}
