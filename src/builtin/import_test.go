package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestImportBuiltin(t *testing.T) {
	load := Import(func(name string) object.Object { return stringValue(name) })
	assertValue(t, load(stringValue("lib.mk")), object.STRING_OBJ, "lib.mk")
	assertError(t, Import(nil)(stringValue("lib.mk")), "module loading is disabled")
	assertError(t, load(), "wrong number of arguments to `import`. got=0, want=1")
	assertError(t, load(intIndex(1)), "argument 1 to `import` must be STRING, got INTEGER")
}
