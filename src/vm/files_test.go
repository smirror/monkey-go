package vm

import (
	"os"
	"testing"

	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
)

func TestFileGrantsBelongToRuntime(t *testing.T) {
	checked := engine.AnalyzeTypes("files.mk", `(write_file("data","日本"),read_file("data"))`)
	p, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, tc := range []struct {
		files fileio.Access
		want  string
	}{
		{fileio.Access{Root: root, Read: true, Write: true}, "(Ok(6), Ok(日本))"},
		{fileio.Access{Root: root, Read: true}, "(Err(permission_denied), Ok(日本))"},
		{fileio.Access{}, "(Err(permission_denied), Err(permission_denied))"},
	} {
		opts := Options{Files: tc.files}
		assertHostExecution(t, p, opts, tc.want)
	}
}

func assertHostExecution(t *testing.T, p *bytecode.Program, opts Options, want string) {
	t.Helper()
	sessionResult, accepted := NewSession(opts).Append(p)
	if !accepted {
		t.Fatal(sessionResult.Diagnostics)
	}
	for _, got := range []Result{sessionResult, RunWithOptions(p, opts)} {
		if len(got.Diagnostics) != 0 {
			t.Fatal(got.Diagnostics)
		}
		if got.Value.Inspect() != want {
			t.Fatal(got.Value.Inspect(), want)
		}
	}
}

func TestHostOperationsRejectMissingOperands(t *testing.T) {
	for _, op := range []bytecode.Opcode{bytecode.ReadFile, bytecode.WriteFile, bytecode.ReadBytes, bytecode.WriteBytes, bytecode.HostCallI64} {
		p := programForTest(t, bytecode.Instruction{Op: op}, bytecode.Instruction{Op: bytecode.Halt})
		assertVMFailure(t, p, "stack underflow")
	}
}

func TestVMByteFileAuthority(t *testing.T) {
	program := compileVMModuleFixture(t, `import std.fs as fs; let dump=fs.writeBytes;(dump("blob",[255,0]),fs.readBytes("blob"))`, nil)
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	assertHostExecution(t, program, Options{Files: fileio.Access{Root: root, Write: true}}, "(Ok(2), Err(permission_denied))")
	assertHostExecution(t, program, Options{Files: fileio.Access{Root: root, Read: true}}, "(Err(permission_denied), Ok([255, 0]))")
	assertHostExecution(t, program, Options{}, "(Err(permission_denied), Err(permission_denied))")
}

func TestVMHostGrantBelongsToExecution(t *testing.T) {
	program := compileVMModuleFixture(t, `import std.host as host;host.callI64("twice",21)`, nil)
	opts := Options{CallI64: func(name string, n int64) (int64, bool) { return 2 * n, name == "twice" }}
	assertHostExecution(t, program, opts, "Ok(42)")
	assertHostExecution(t, program, Options{}, "Err(permission_denied)")
	if _, ok := bytecode.BuiltinOperand("hostCallI64"); ok {
		t.Fatal("host callback leaked into value operands")
	}
}
