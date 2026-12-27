package conformance

import "testing"

func TestStandardReexportsAndInitializationOrder(t *testing.T) {
	const declarations = `export let zone=t.utc; export let decode=j.decode; export let encode=b.encodeUTF8;`
	const legacy = `{"zone":t.utc,"decode":j.decode,"encode":b.encodeUTF8}`
	for _, exports := range []string{declarations, legacy} {
		fixture := Case{Name: "standard reexports", Modules: map[string]string{
			"wrapper.mk": `print("before");let t=import("std:time");let j=import("std:json");let b=import("std:bytes");print("after");` + exports,
		}}
		got := checkedPair(t, fixture)(Step{File: "main.mk", Source: `let a=import("wrapper.mk");let b=import("./wrapper.mk");
let time=import("std:time");let json=import("std:json");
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
