package conformance

import (
	"strconv"
	"strings"
	"testing"
)

const jsonModule = `let j=import("std:json");`

func TestStandardJSONRoundTrip(t *testing.T) {
	const round = jsonModule + `fn round(text:String)->Result<String,String>{j.encode(j.decode(text)?)};
		round(`
	for _, text := range []string{
		"null", "true", "false", "-0.000E+12", "1e400", "9007199254740993",
		`{"z":[null,{},1.0,"🐒"],"a":false}`,
		`["a\nb","x\"y","\u0000","<>&"]`,
	} {
		checkValue(t, round+strconv.Quote(text)+")", "Ok("+text+")")
	}
	checkValue(t, jsonModule+`j.decode(" [null, \"null\", true] ")`, "Ok(Value.List([Value.Null, Value.Text(null), Value.Boolean(true)]))")
	checkValue(t, jsonModule+`let v:j.Value=j.Value.Object([("x",j.Value.Number("-0")),("y",j.Value.Null)]);j.encode(v)`, `Ok({"x":-0,"y":null})`)
}

func TestStandardJSONErrors(t *testing.T) {
	for _, text := range []string{"", "01", "[1,]", "[", "true false", "null?", "NaN", "1e-", "{\"k\":", "{\"a\":1", `"\ud800"`, `"\udfff"`} {
		checkValue(t, jsonModule+"j.decode("+strconv.Quote(text)+")", "Err(invalid_json)")
	}
	for _, text := range []string{"1 2", "[0]", " 1", "-", "01", "false", "1.0 ", "NaN"} {
		checkValue(t, jsonModule+"j.encode(j.Value.Number("+strconv.Quote(text)+"))", "Err(invalid_number)")
	}
	checkValue(t, jsonModule+`j.decode("{\"a\":1,\"\\u0061\":2}")`, "Err(duplicate_key)")
	checkValue(t, jsonModule+`j.encode(j.Value.Object([("a",j.Value.Null),("a",j.Value.Null)]))`, "Err(duplicate_key)")
	for _, bad := range []string{`j.encode(42)`, `j.encode(none())`, `j.encode(())`, `j.Value.Number(5)`, `j.jsonDecode("1",j.Value.Null)`, `jsonEncode(1)`, `enum Value{Null};j.encode(Value.Null)`} {
		got := compareChecked(t, jsonModule+"print(42);"+bad)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(bad, got)
		}
	}
}

func TestStandardJSONDepth(t *testing.T) {
	nested := strings.Repeat("[", 64) + "null" + strings.Repeat("]", 64)
	checkValue(t, jsonModule+`fn round(t:String)->Result<String,String>{j.encode(j.decode(t)?)};round("`+nested+`")`, "Ok("+nested+")")
	checkValue(t, jsonModule+`j.decode("[`+nested+`]")`, "Err(too_deep)")
	checkValue(t, jsonModule+`let mut v=j.Value.Null;for _ in range(65){v=j.Value.List([v])};j.encode(v)`, "Err(too_deep)")
}

func TestStandardJSONModuleIdentity(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"lib.mk": `let json=import("std:json");fn value()->json.Value{json.Value.Number("42")};{"value":value}`,
	}})
	for _, src := range []string{
		jsonModule + `let lib=import("lib.mk");let n:j.Value=lib.value();j.encode(n)`,
		`let encode=import("std:json").encode;encode(n)`,
		`match j.decode("42"){Ok(j.Value.Number(digits))=>ok(digits),_=>err("unknown")}`,
	} {
		got := run(Step{File: "main.mk", Source: src})
		if got.Value == nil || got.Value.Inspect != "Ok(42)" {
			t.Fatalf("%s: %+v", src, got)
		}
	}
}
