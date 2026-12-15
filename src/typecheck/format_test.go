package typecheck_test

import "testing"

func TestFormatTypes(t *testing.T) {
	checkType(t, `fn label(n:i64){f"label={n:08x}"};label(7)`, "String")
	checkType(t, `"n".format("s")`, "String")
	reject(t, `let spec="x";1.format(spec)`, "requires a string literal")
	reject(t, `f"{false:x}"`, "does not match receiver type Bool")
	reject(t, `f"{1:10.1d}"`, "precision requires f")
	reject(t, `f"{()}"`, "primitive scalar receiver")
}
