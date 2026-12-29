package engine

import (
	"testing"

	"monkey-go/src/diagnostic"
)

func TestPythonImportUncheckedMap(t *testing.T) {
	s := moduleSession(memoryModules{"utils.mk": `{"add": fn(x) { x+2 }}`})
	assertValue(t, s.Execute("main.mk", `from utils import add as plus; plus(40)`), "42")
	checkDiagnostic(t, s.Execute("next.mk", `from utils import absent`), diagnostic.Runtime, "unknown module export absent")
}
