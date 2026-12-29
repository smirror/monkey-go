package conformance

import (
	"monkey-go/src/engine"
	"reflect"
	"testing"
)

func TestCheckedHostCallback(t *testing.T) {
	for _, factory := range []Factory{checkedInterpreter, checkedVM} {
		var calls []int64
		s := factory(engine.Options{CallI64: func(name string, n int64) (int64, bool) {
			calls = append(calls, n)
			return n + 1, name == "next"
		}})
		for _, source := range []string{
			`import std.host as host;host.callI64("next",1);let bad:i64=true`,
			`import std.host as host;host.callI64("next",true)`,
			`hostCallI64("next",1)`,
		} {
			if got := s.Execute("bad.mk", source); len(got.Diagnostics) == 0 {
				t.Fatal(source, got)
			}
		}
		const start = `import std.host as host;let call=host.callI64;fn step(n:i64)->Result<i64,String>{let k=call("next",n)?;call("next",k)};step(40)`
		requirePerformanceResult(t, s.Execute("start.mk", start), "RESULT", "Ok(42)")
		requirePerformanceResult(t, s.Execute("later.mk", `call("missing",7)`), "RESULT", "Err(callback_failed)")
		if !reflect.DeepEqual(calls, []int64{40, 41, 7}) {
			t.Fatal(calls)
		}
	}
}

func TestCheckedHostGrant(t *testing.T) {
	checkValue(t, `import std.host as host;host.callI64("next",41)`, "Err(permission_denied)")
	checkValue(t, `fn hostCallI64(key:String, n:i64){n+1};hostCallI64("user",41)`, "42")
	for _, factory := range []Factory{checkedInterpreter, checkedVM} {
		opts := engine.Options{Modules: engine.ModuleOptions{Source: fixtureModules{
			"lib.mk":   `import std.host as host;{"invoke":host.callI64}`,
			"std:host": `{"forged":true}`,
		}}}
		opts.CallI64 = func(name string, n int64) (int64, bool) { return n, name == "echo" }
		s := factory(opts)
		got := s.Execute("entry.mk", `import lib as lib;lib.invoke("echo",9223372036854775807)`)
		requirePerformanceResult(t, got, "RESULT", "Ok(9223372036854775807)")
	}
}
