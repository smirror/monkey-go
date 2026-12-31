package evaluator

import (
	"monkey-go/src/types"
	"testing"
)

func TestDynamicMethodSignatureBoundary(t *testing.T) {
	layout, _ := types.NewStruct("Number", nil)
	other, _ := types.NewStruct("Number", nil)
	required, _ := types.Callable(nil, types.I64)
	for _, tc := range []struct {
		name       string
		receiver   *types.Type
		result     *types.Type
		lazy, want bool
	}{
		{"exact", layout, types.I64, false, true},
		{"other nominal", other, types.I64, false, false},
		{"wrong result", layout, types.Text, false, false},
		{"lazy receiver", layout, types.I64, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn, _ := types.Callable([]types.Parameter{{Type: tc.receiver, ByName: tc.lazy}}, tc.result)
			if got := types.MatchesBoundMethod(fn, required, layout); got != tc.want {
				t.Fatal(got)
			}
		})
	}
	if types.MatchesBoundMethod(required, required, layout) || types.MatchesBoundMethod(types.I64, required, layout) {
		t.Fatal("accepted invalid receiver signature")
	}
}

func TestBoundMethodArgumentMode(t *testing.T) {
	receiver, _ := types.NewStruct("Item", nil)
	lazy := types.Parameter{Type: types.I64, ByName: true}
	method, _ := types.Callable([]types.Parameter{{Type: receiver}, lazy}, types.Text)
	for _, arg := range []types.Parameter{lazy, {Type: types.I64}, {Type: types.Text, ByName: true}} {
		required, _ := types.Callable([]types.Parameter{arg}, types.Text)
		if types.MatchesBoundMethod(method, required, receiver) != (arg == lazy) {
			t.Errorf("incorrect match for %s", required)
		}
	}
}
