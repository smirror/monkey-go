package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVMModuleCLI(t *testing.T) {
	root, entry := writeModuleCLIInputs(t)
	code, out, errOut := invoke([]string{"run", "--engine=vm", "--module-root", root, entry}, "")
	if code != ExitOK || out != "42\n" || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut = invoke([]string{"repl", "--engine=vm", "--module-root", root}, `import math as math;`+"\nmath.add(2)\nexit\n")
	if code != ExitOK || errOut != "" || !strings.Contains(out, ">> 42\n") {
		t.Fatal(code, out, errOut)
	}
}

func writeModuleCLIInputs(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	lib := filepath.Join(root, "math.mk")
	entry := filepath.Join(root, "entry.mk")
	if err := os.WriteFile(lib, []byte(`fn add(x:i64)->i64{x+40};{"add":add}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(`import math as math;print(math.add(2))`), 0600); err != nil {
		t.Fatal(err)
	}
	return root, entry
}
