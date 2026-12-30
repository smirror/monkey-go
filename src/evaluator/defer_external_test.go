package evaluator_test

import (
	"bytes"
	"monkey-go/src/engine"
	"testing"
)

func TestCheckedDeferInterpreter(t *testing.T) {
	for _, tc := range []struct{ name, source, want, output string }{
		{"receiver and specialization", `struct Item { x:i64 }
			method Item.show(self, y:i64) { print(self.x); print(y) }
			fn item(x:i64) { print("receiver"); Item{x:x} }
			fn sink<T>(lazy x:T) { print(x) }
			fn f() {
				let mut x = 1;
				defer item(x).show(x);
				defer sink<i64>(x);
				defer { print(x); print("block") }
				x = 2; print("body"); x
			} f()`, "2", "receiver\nbody\n2\nblock\n2\n1\n1\n"},
		{"propagation during registration", `fn f(x:Option<i64>)->Option<i64> {
				defer print("end");
				defer print(x?);
				some(1)
			} f(none())`, "None", "end\n"},
		{"dynamic method", `interface Show { show(self)->Unit }
			struct Item { x:i64 }
			impl Item:Show { show(self) { print(self.x) } }
			fn f(x:dyn Show) { defer x.show(); print("body") }
			f(Item{x:7})`, "()", "body\n7\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			s := engine.NewSession(engine.Options{Typed: true, Stdout: &out})
			r := s.Execute("defer.mk", tc.source)
			if len(r.Diagnostics) != 0 {
				t.Fatal(r.Diagnostics)
			}
			if r.Value.Inspect() != tc.want || out.String() != tc.output {
				t.Fatalf("result = %s, output = %q", r.Value.Inspect(), out.String())
			}
		})
	}
}
