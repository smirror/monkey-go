package conformance

import "testing"

func TestDeferModuleCalls(t *testing.T) {
	const lib = `print(label);
		export fn log<T>(x:T){print(label); print(x)}
		export fn work(x:i64){defer {print(label); print(x)}; x+1}
		export fn cleanup(x:i64){work(x); ()}`
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"a.mk": `let label="A";` + lib,
		"b.mk": `let label="B";` + lib,
	}})
	got := run(Step{File: "main.mk", Source: `
		let a=import("a.mk"); let b=import("b.mk");
		let cleanup=import("a.mk").cleanup;
		fn demo(){
			defer cleanup(3);
			defer b.log<i64>(2);
			print("body");
			42
		}; demo()`})
	assertDeferOutcome(t, got, "42", "A\nB\nbody\nB\n2\nA\n3\n")

	got = run(Step{File: "next.mk", Source: `print(b.work(4)); a.work(5)`})
	assertDeferOutcome(t, got, "6", "B\n4\n5\nA\n5\n")
}
