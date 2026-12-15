package evaluator

import (
	"testing"

	"monkey-go/src/object"
)

func TestCaptureMissingKeyRequiresInsertion(t *testing.T) {
	h := &object.HashMap{}
	key := &object.Integer{Value: 1}
	if _, _, err := CaptureIndexedUpdate(h, key, false); err == nil {
		t.Fatal("missing key accepted for compound assignment")
	}
	old, replace, err := CaptureIndexedUpdate(h, key, true)
	if err != nil {
		t.Fatal(err)
	}
	if old != nil || replace == nil {
		t.Fatal(old, err)
	}
	value := &object.Integer{Value: 42}
	next := replace(value).(*object.HashMap)
	if len(h.Pairs) != 0 || next.Pairs[key.HashKey()].Value != value {
		t.Fatal("expected isolated insertion")
	}
}
