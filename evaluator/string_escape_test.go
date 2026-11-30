package evaluator

import (
	"monkey-go/object"
	"testing"
)

func TestDecodedStringValuesAndEquality(t *testing.T) {
	value := evalOperatorInput(t, "\"あ\\n\\t\\r\\\"\\\\🙂\"")
	got, ok := value.(*object.String)
	if !ok {
		t.Fatalf("expected string, got %T", value)
	}
	if got.Value != "あ\n\t\r\"\\🙂" {
		t.Fatalf("unexpected decoded string: %q", got.Value)
	}
	testBooleanObject(t, evalOperatorInput(t, "\"a\\nb\" == \"a\nb\""), true)
	testBooleanObject(t, evalOperatorInput(t, "\"a\\nb\" != \"a\tb\""), true)
	testIntegerObject(t, evalOperatorInput(t, "unwrap_or({\"a\\nb\": 42}[\"a\nb\"], -1)"), 42)
	testIntegerObject(t, evalOperatorInput(t, "len(\"あ\\n🙂\")"), 3)
}

func TestBlockCommentEvaluation(t *testing.T) {
	testIntegerObject(t, evalOperatorInput(t, "/* ignored */ let x = 20; /* /* nested */ } */ x + 22"), 42)
	testIntegerObject(t, evalOperatorInput(t, "1/* comment */+2"), 3)
}
