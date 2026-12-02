package evaluator

import (
	"monkey-go/src/object"
	"monkey-go/src/token"
	"testing"
)

func TestValueOperatorBackendAPI(t *testing.T) {
	left, right := &object.Integer{Value: 40}, &object.Integer{Value: 2}
	if got := ApplyBinary("+", left, right, token.Span{}).Inspect(); got != "42" {
		t.Fatal(got)
	}
	if got := ApplyUnary("-", right, token.Span{}).Inspect(); got != "-2" {
		t.Fatal(got)
	}
	if _, ok := ApplyBinary("/", right, &object.Integer{}, token.Span{}).(*object.Error); !ok {
		t.Fatal("division by zero did not return error")
	}
}
