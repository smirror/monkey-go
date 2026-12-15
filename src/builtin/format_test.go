package builtin

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestPrimitiveFormat(t *testing.T) {
	n, _ := object.NewFixedInteger(types.I8, -128)
	assertValue(t, Format(n, stringValue("06X")), object.STRING_OBJ, "-00080")
	assertValue(t, Format(&object.Integer{Value: 42}, stringValue("o")), object.STRING_OBJ, "52")
	assertValue(t, Format(&object.Float{Value: 0.125}, stringValue(".2f")), object.STRING_OBJ, "0.12")
	assertValue(t, Format(&object.Float32{Value: 1.5}, stringValue("f")), object.STRING_OBJ, "1.500000")
	assertValue(t, Format(stringValue("\xff"), stringValue("2s")), object.STRING_OBJ, " \xff")
	assertValue(t, Format(stringValue("%s"), stringValue("")), object.STRING_OBJ, "%s")
	assertType(t, Format(), object.ERROR_OBJ)
	assertType(t, Format(n, n), object.ERROR_OBJ)
	assertType(t, Format(n, stringValue("%x")), object.ERROR_OBJ)
}

func TestFormatNonFinite(t *testing.T) {
	assertError(t, Format(&object.Float{Value: math.Inf(1)}, stringValue(".2f")), "non-finite float value")
	assertError(t, Format(&object.Float32{Value: float32(math.NaN())}, stringValue("")), "non-finite float value")
}
