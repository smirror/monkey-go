package conformance

import "testing"

const timeModule = `import std.time as t;`

func TestStandardDates(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`let d:t.Date=t.Date{year:1,month:2,day:3};t.formatDate(d)`, "Ok(0001-02-03)"},
		{`t.formatDate(t.Date{year:2024,month:2,day:30})`, "Err(invalid_date)"},
		{`t.parseDate("1900-02-29")`, "Err(invalid_date)"},
		{`t.parseDate("2000-02-29")`, "Ok(Date {year: 2000, month: 2, day: 29})"},
		{`let z=t.Timezone{minutes:-210};t.dateAt(t.Instant{unixSeconds:0},z)`, "Ok(Date {year: 1969, month: 12, day: 31})"},
		{`t.parseInstant("1970-01-01T08:59:59+09:00")`, "Ok(Instant {unixSeconds: -1})"},
		{`t.parseInstant("1970-01-01T00:00:00-00:00")`, "Err(invalid_time)"},
		{`let f=t.formatInstant;f(t.Instant{unixSeconds:0},t.Timezone{minutes:345})`, "Ok(1970-01-01T05:45:00+05:45)"},
		{`t.formatInstant(t.Instant{unixSeconds:0},t.Timezone{minutes:1440})`, "Err(invalid_offset)"},
		{`t.parseInstant("0001-01-01T00:00:00+00:01")`, "Err(overflow)"},
		{`t.parseInstant("9999-12-31T23:59:59-00:01")`, "Err(overflow)"},
		{`t.dateAt(t.Instant{unixSeconds:-62135596800},t.Timezone{minutes:-1})`, "Err(overflow)"},
	} {
		checkValue(t, timeModule+tc.expr, tc.want)
	}
}

func TestTimeArithmetic(t *testing.T) {
	const bounds = timeModule + `let lo=t.Instant{unixSeconds:-62135596800};let hi=t.Instant{unixSeconds:253402300799};`
	checkValue(t, bounds+`(t.formatInstant(lo,t.utc),t.formatInstant(hi,t.utc))`, "(Ok(0001-01-01T00:00:00Z), Ok(9999-12-31T23:59:59Z))")
	checkValue(t, bounds+`(t.between(lo,hi),t.between(hi,lo))`, "(Ok(Duration {seconds: 315537897599}), Ok(Duration {seconds: -315537897599}))")
	checkValue(t, bounds+`fn round(a:t.Instant,b:t.Instant)->Result<Bool,String>{ok(t.add(a,t.between(a,b)?)?==b)}; (round(lo,hi),round(hi,lo))`, "(Ok(true), Ok(true))")
	for _, expr := range []string{
		`t.add(lo,t.Duration{seconds:-1})`, `t.add(hi,t.Duration{seconds:1})`,
		`t.add(lo,t.Duration{seconds:-9223372036854775808})`, `t.add(hi,t.Duration{seconds:9223372036854775807})`,
		`t.between(t.Instant{unixSeconds:-9223372036854775808},hi)`, `t.between(lo,t.Instant{unixSeconds:253402300800})`,
		`t.formatInstant(t.Instant{unixSeconds:253402300800},t.Timezone{minutes:-1})`,
	} {
		checkValue(t, bounds+expr, "Err(overflow)")
	}
}

func TestTimeIdentity(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"clock.mk": `import std.time as t;let epoch=t.Instant{unixSeconds:0};{"epoch":epoch}`,
	}})
	for _, src := range []string{
		timeModule + `import clock as clock;let start:t.Instant=clock.epoch;t.formatInstant(start,t.utc)`,
		`from std.time import formatInstant;formatInstant(start,t.utc)`,
	} {
		got := run(Step{File: "main.mk", Source: src})
		if got.Value == nil || got.Value.Inspect != "Ok(1970-01-01T00:00:00Z)" {
			t.Fatal(src, got)
		}
	}
}

func TestTimeSignatures(t *testing.T) {
	for _, expr := range []string{
		`t.add(t.Instant{unixSeconds:0},t.Instant{unixSeconds:1})`,
		`t.formatInstant(t.Duration{seconds:0},t.utc)`,
		`t.dateAt(t.Instant{unixSeconds:0},0)`,
		`t.formatDate(t.Instant{unixSeconds:0})`,
		`t.parseInstant(42)`, `timeParseDate("2024-01-01")`, `t.timeFormatInstant(0,0)`, `t.now()`,
	} {
		got := compareChecked(t, timeModule+"print(42);"+expr)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(expr, got)
		}
	}
}
