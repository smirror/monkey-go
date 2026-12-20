package builtin

import (
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"os"
	"path/filepath"
	"testing"
)

func TestFileBuiltinResults(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	access := fileio.Access{Root: root, Read: true, Write: true}
	read, write := ReadFile(access), WriteFile(access)
	assertValue(t, write(stringValue("text"), stringValue("日本")), object.RESULT_OBJ, "Ok(6)")
	assertValue(t, read(stringValue("text")), object.RESULT_OBJ, "Ok(日本)")
	assertValue(t, read(stringValue("absent")), object.RESULT_OBJ, "Err(not_found)")
	if got, err := os.ReadFile(filepath.Join(dir, "text")); err != nil || string(got) != "日本" {
		t.Fatalf("unexpected host contents: %q, %v", got, err)
	}
}

func TestFileBuiltinsDeniedByDefault(t *testing.T) {
	access := fileio.Access{}
	read, write := ReadFile(access), WriteFile(access)
	assertValue(t, read(stringValue("file")), object.RESULT_OBJ, "Err(permission_denied)")
	assertValue(t, write(stringValue("file"), stringValue("x")), object.RESULT_OBJ, "Err(permission_denied)")
}

func TestFileBuiltinMisuse(t *testing.T) {
	read, write := ReadFile(fileio.Access{}), WriteFile(fileio.Access{})
	assertError(t, read(), "wrong number of arguments to `read_file`. got=0, want=1")
	assertError(t, read(intIndex(1)), "argument 1 to `read_file` must be STRING, got INTEGER")
	assertError(t, write(stringValue("file")), "wrong number of arguments to `write_file`. got=1, want=2")
	assertError(t, write(intIndex(1), stringValue("x")), "argument 1 to `write_file` must be STRING, got INTEGER")
	assertError(t, write(stringValue("file"), None()), "argument 2 to `write_file` must be STRING, got OPTION")
}

func TestByteFilePrimitives(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	access := fileio.Access{Root: root, Read: true, Write: true}
	read, write := ReadBytes(access), WriteBytes(access)
	path := stringValue("blob")
	assertValue(t, read(path), object.RESULT_OBJ, "Err(not_found)")
	assertValue(t, write(path, byteArray([]byte{0, 255})), object.RESULT_OBJ, "Ok(2)")
	assertValue(t, read(path), object.RESULT_OBJ, "Ok([0, 255])")
	assertValue(t, ReadFile(access)(path), object.RESULT_OBJ, "Err(invalid_utf8)")
	assertError(t, write(path, ints(1)), "expected u8 at index 0")
	assertValue(t, read(path), object.RESULT_OBJ, "Ok([0, 255])")
	assertValue(t, WriteBytes(fileio.Access{})(path, byteArray("a")), object.RESULT_OBJ, "Err(permission_denied)")
	assertError(t, write(path), "writeBytes requires a path and Array<u8>")
}

func TestModuleFileFunctions(t *testing.T) {
	var names []string
	for fn := range ModuleFunctions("std:fs", fileio.Access{}) {
		checkPrimitiveArguments(t, fn)
		names = append(names, fn.Name)
	}
	if len(names) != 2 {
		t.Fatal(names)
	}
	for fn := range StandardFunctions() {
		if fn.Module == "std:fs" {
			t.Fatal("ambient authority", fn.Name)
		}
	}
	for fn := range ModuleFunctions("std:math", fileio.Access{}) {
		if fn.Module != "std:math" {
			t.Fatal(fn.Name)
		}
		break
	}
}
