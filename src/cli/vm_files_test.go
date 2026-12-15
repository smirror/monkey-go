package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVMFileAndModuleRootsAreIndependent(t *testing.T) {
	for _, flag := range []string{"--types", "--engine=vm"} {
		t.Run(flag, func(t *testing.T) { checkSeparateRoots(t, flag) })
	}
}

func checkSeparateRoots(t *testing.T, flag string) {
	t.Helper()
	modules, entry := writeModuleCLIInputs(t)
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "math.mk"), []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	source := `let m=import("math.mk");print(m.add(2));print(read_file("math.mk"));print(write_file("math.mk","changed"))`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"run", flag, "--module-root", modules}
	checkFileCommand(t, append(args, entry), "42\nErr(permission_denied)\nErr(permission_denied)\n")
	args = append(args, "--fs-root", data)
	checkFileCommand(t, append(args, entry), "42\nOk(data)\nErr(permission_denied)\n")
	checkFileCommand(t, append(args, "--fs-write", entry), "42\nOk(data)\nOk(7)\n")
	checkFileCommand(t, append(args, entry), "42\nOk(changed)\nErr(permission_denied)\n")
}
