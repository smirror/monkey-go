package methods

import (
	"monkey-go/src/types"
	"testing"
)

func TestFormatGrammar(t *testing.T) {
	for typ, formats := range map[*types.Type][]string{
		types.Bool: {""}, types.Text: {"", "s", "4096s"}, types.I128: {"", "b", "o", "d", "x", "X", "04096x"}, types.F32: {"", "f", ".0f", "03.100f"},
	} {
		for _, spec := range formats {
			if err := CheckFormat(typ, spec); err != nil {
				t.Errorf("%v %q: %v", typ, spec, err)
			}
		}
	}
}

func TestRejectUnsafeOrIncompatibleFormats(t *testing.T) {
	for typ, formats := range map[*types.Type][]string{
		nil: {""}, types.Bool: {"s", "x"}, types.Text: {"02s", "x", "4097s"}, types.I64: {"*d", "%d", "[2]d", "d%d", "0d", "00d", "2.4x", "d\n", "⁴d"}, types.F64: {"d", ".101f", "1e2f"},
	} {
		for _, spec := range formats {
			if err := CheckFormat(typ, spec); err == nil {
				t.Errorf("accepted %v %q", typ, spec)
			}
		}
	}
}
