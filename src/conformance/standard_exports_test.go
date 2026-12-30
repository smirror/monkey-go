package conformance

import "testing"

func TestStandardReexportsAndInitializationOrder(t *testing.T) {
	const declarations = `export let zone=t.utc; export let decode=j.decode; export let encode=b.encodeUTF8;`
	const legacy = `{"zone":t.utc,"decode":j.decode,"encode":b.encodeUTF8}`
	for _, exports := range []string{declarations, legacy} {
		fixture := Case{Name: "standard reexports", Modules: map[string]string{
			"wrapper.mk": `print("before");import std.time as t;import std.json as j;import std.bytes as b;print("after");` + exports,
		}}
		got := checkedPair(t, fixture)(Step{File: "main.mk", Source: `import wrapper as a;import "./wrapper.mk" as b;
import std.time as time;import std.json as json;
let zone:time.Timezone=a.zone;let item:Result<json.Value,String>=b.decode("null");
(zone.minutes,item.isOk(),a.encode("abc").isOk())`})
		if got.Value == nil || got.Value.Inspect != "(0, true, true)" {
			t.Fatalf("%s: %+v", exports, got)
		}
		if got.Stdout != "before\nafter\n" {
			t.Errorf("initializer trace: %q", got.Stdout)
		}
	}
}
