package compiler_test

import (
	"bytes"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

func assertSameValue(t *testing.T, actual, expected object.Object) {
	t.Helper()
	if actual == nil {
		if expected != nil {
			t.Fatal("VM has no result")
		}
		return
	}
	if expected == nil {
		t.Fatal("interpreter has no result")
	}
	if actual.Type() != expected.Type() {
		t.Fatalf("VM type %v differs from interpreter %v", actual.Type(), expected.Type())
	}
	equal, err := object.EqualValues(actual, expected)
	if err != nil {
		t.Fatal(err)
	}
	if !equal {
		t.Fatalf("VM %v differs from interpreter %v", actual, expected)
	}
}

func TestCheckedBytecodeMatchesInterpreter(t *testing.T) {
	for _, source := range []string{
		"", "42", "()", "true", "\"text\"", "1.5", "let x: f64 = 42; x",
		"let mut x = 1; x = 2; x", "let x = 1; let x = \"s\"; x",
		"1 + 2 * 3", "-42", "!(1 == 2)", "1.5 + 2", "9007199254740993 > 9007199254740992.0",
		"\"a\" + \"b\"", "if (true) { 42 } else { 0 }", "if (false) { 1 } else { 2 }",
		"if (true) { 42 }", "if (false) { 42 }", "if (true) {} else { () }",
		"false && (1 / 0 == 1)", "true || (1 / 0 == 1)", "true && false", "false || true",
		"return 42; 7", "if (true) { return 42; }; 0", "return;",
		"let flag = true; 1 + if (flag) { return 42; } else { 2 }",
		"[1, 2, 3]", "let xs: Array[i64] = []; xs", "[1, 2][-1]", "\"日本\"[1]", "[1][10]",
	} {
		t.Run(source, func(t *testing.T) {
			program, reports := compiler.Compile(engine.AnalyzeTypes("vm.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			actual := vm.Run(program)
			expected := engine.NewSession(engine.Options{Typed: true}).Execute("vm.mk", source)
			if len(actual.Diagnostics) != 0 || len(expected.Diagnostics) != 0 {
				t.Fatalf("diagnostics: VM %v interpreter %v", actual.Diagnostics, expected.Diagnostics)
			}
			assertSameValue(t, actual.Value, expected.Value)
		})
	}
}

func TestCheckedBytecodeRuntimeErrors(t *testing.T) {
	for _, source := range []string{"1 / 0", "9223372036854775807 + 1", "1 % 0", "1.0 / 0.0"} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("vm.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			actual := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("vm.mk", source)
			if len(actual.Diagnostics) != 1 {
				t.Fatalf("VM diagnostics: %v", actual.Diagnostics)
			}
			if len(want.Diagnostics) != 1 {
				t.Fatalf("interpreter diagnostics: %v", want.Diagnostics)
			}
			a, b := actual.Diagnostics[0], want.Diagnostics[0]
			if a.Kind != b.Kind {
				t.Fatalf("different diagnostic kinds: %v / %v", a, b)
			}
			if a.Message != b.Message {
				t.Fatalf("different diagnostics: %v / %v", a, b)
			}
			if a.Span.Start != b.Span.Start {
				t.Fatalf("different diagnostic positions: %v / %v", a, b)
			}
		})
	}
}

func TestCompilerRejectsUnsupportedAndUncheckedSource(t *testing.T) {
	for _, source := range []string{"1 + true", "fn(x: i64) { x }", "let x = 1; print(x)", "let x = {1: 2}; x", "while true { break; }", "let mut x = 1; x += 1"} {
		t.Run(source, func(t *testing.T) {
			if p, reports := compiler.Compile(engine.AnalyzeTypes("vm.mk", source)); p != nil || len(reports) == 0 {
				t.Fatal("unsupported source compiled")
			}
		})
	}
	if p, reports := compiler.Compile(nil); p != nil || len(reports) == 0 {
		t.Fatal("missing analysis accepted")
	}
	session := engine.NewTypeSession()
	session.Analyze("first.mk", "let x = 1")
	_, reports := compiler.Compile(session.Analyze("second.mk", "x"))
	if len(reports) != 1 || !strings.Contains(reports[0].Message, "not available") {
		t.Fatal("previous-source binding silently accepted")
	}
}

func TestCompilerDeterministicBytecode(t *testing.T) {
	source := "let x = 1; if (x > 0) { x + 1 } else { 0 }"
	first, a := compiler.Compile(engine.AnalyzeTypes("vm.mk", source))
	second, b := compiler.Compile(engine.AnalyzeTypes("vm.mk", source))
	if len(a)+len(b) != 0 {
		t.Fatal(a, b)
	}
	if !bytes.Equal(first.Code, second.Code) {
		t.Fatal("non-deterministic instruction stream")
	}
}

func TestCheckedConstantPoolUsesFoldedInitializers(t *testing.T) {
	source := "const n=6*7; const values=[n,2]; values[0]"
	checked := engine.AnalyzeTypes("const.mk",source)
	program, reports := compiler.Compile(checked)
	if len(reports)!=0 {t.Fatal(reports)}
	actual:=vm.Run(program)
	expected:=engine.NewSession(engine.Options{Typed:true}).Execute("const.mk",source)
	if len(actual.Diagnostics)!=0 || len(expected.Diagnostics)!=0 {t.Fatal(actual.Diagnostics,expected.Diagnostics)}
	assertSameValue(t,actual.Value,expected.Value)
	for _, literal:=range program.Constants {
		if literal.Integer==6 || literal.Integer==7 {
			t.Fatal("unfolded constant operands entered the pool")
		}
	}
	if _,reports:=compiler.Compile(engine.AnalyzeTypes("const.mk","const n=1/0; n"));len(reports)==0 {
		t.Fatal("invalid constant was compiled")
	}
}

func TestUserMethodsRemainInterpreterOnly(t *testing.T) {
	checked:=engine.AnalyzeTypes("methods.mk","struct P{x:i64}; fn P.get(self){self.x}; new P{x:42}.get()")
	if len(checked.Diagnostics)!=0 {t.Fatal(checked.Diagnostics)}
	if p,reports:=compiler.Compile(checked);p!=nil || len(reports)==0 {t.Fatal("user method unexpectedly compiled")}
}

func TestCompilerRejectsUnsupportedFixedWidthValues(t *testing.T) {
	for _,source:=range []string{"let x:i32=42; x","let x:f32=0.1; x","const x:u8=42; x","const a:Array[u8]=[1,2]; a","u32.from(42)"} {
		checked:=engine.AnalyzeTypes("fixed.mk",source)
		if len(checked.Diagnostics)!=0 {t.Fatal(checked.Diagnostics)}
		if p,reports:=compiler.Compile(checked);p!=nil || len(reports)==0 {t.Fatal("narrow value entered legacy bytecode",source)}
	}
}

func TestWideLiteralBackendBoundary(t *testing.T) {
	for _,source:=range []string{
		"let x:u64=18446744073709551615; x",
		"const x:i128=-170141183460469231731687303715884105728; x",
		"const a:Array[u128]=[18446744073709551616]; a",
	}{
		checked:=engine.AnalyzeTypes("wide.mk",source)
		if len(checked.Diagnostics)!=0 {t.Fatal(checked.Diagnostics)}
		if p,reports:=compiler.Compile(checked);p!=nil || len(reports)==0 {t.Fatal("wide value entered legacy bytecode")}
	}
	for _,source:=range []string{"-9223372036854775808","let x:f64=18446744073709551616; x"} {
		checked:=engine.AnalyzeTypes("wide.mk",source)
		program,reports:=compiler.Compile(checked)
		if len(reports)!=0 {t.Fatal(reports)}
		actual:=vm.Run(program)
		expected:=engine.NewSession(engine.Options{Typed:true}).Execute("wide.mk",source)
		if len(actual.Diagnostics)!=0 || len(expected.Diagnostics)!=0 {t.Fatal(actual.Diagnostics,expected.Diagnostics)}
		assertSameValue(t,actual.Value,expected.Value)
	}
}

func TestInterfaceConstraintRemainsInterpreterOnly(t *testing.T) {
	checked:=engine.AnalyzeTypes("interfaces.mk","interface Reader{method read()->i64}; let f=fn[T:Reader](x:T)->i64{x.read()}; struct P{x:i64}; impl P: Reader {method read(self){self.x}}; f(new P{x:42})")
	if len(checked.Diagnostics)!=0 {t.Fatal(checked.Diagnostics)}
	if p,reports:=compiler.Compile(checked);p!=nil || len(reports)==0 {t.Fatal("unsupported interface constraints compiled")}
}
