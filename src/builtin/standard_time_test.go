package builtin

import (
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestTimeHostBoundary(t *testing.T) {
	text := func(v string) object.Object { return &object.String{Value: v} }
	for _, tc := range []struct {
		result object.Object
		want   string
	}{
		{timeParseDate(text("0001-01-01")), "Ok((1, 1, 1))"},
		{timeParseDate(text("2000-02-29")), "Ok((2000, 2, 29))"},
		{timeParseDate(text("1900-02-29")), "Err(invalid_date)"},
		{timeParseDate(text("0000-01-01")), "Err(invalid_date)"},
		{timeParseDate(text("1-1-1")), "Err(invalid_date)"},
		{timeParseDate(text("\xff")), "Err(invalid_utf8)"},
		{timeParseInstant(text("1969-12-31T23:59:59Z")), "Ok(-1)"},
		{timeParseInstant(text("1970-01-01T00:00:00+00:00")), "Ok(0)"},
		{timeParseInstant(text("1970-01-01T05:45:00+05:45")), "Ok(0)"},
		{timeParseInstant(text(strings.Repeat("0", maxDataBytes+1))), "Err(too_large)"},
		{timeFormatInstant(integerValue(0), integerValue(-1439)), "Ok(1969-12-31T00:01:00-23:59)"},
		{timeFormatInstant(integerValue(0), integerValue(1439)), "Ok(1970-01-01T23:59:00+23:59)"},
		{timeFormatInstant(integerValue(0), integerValue(-1440)), "Err(invalid_offset)"},
		{timeFormatInstant(integerValue(0), integerValue(1440)), "Err(invalid_offset)"},
		{timeFormatInstant(integerValue(-62135596800), integerValue(-1)), "Err(overflow)"},
		{timeFormatInstant(integerValue(253402300799), integerValue(1)), "Err(overflow)"},
	} {
		if got := tc.result.Inspect(); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}

func TestWholeSecondProfile(t *testing.T) {
	for _, text := range []string{
		"", "0000-01-01T00:00:00Z", "2023-02-29T12:00:00Z",
		"2024-01-01T00:00:00", "2024-01-01T24:00:00Z", "2024-01-01T2:00:00Z",
		"2024-01-01T23:59:60Z", "2024-01-01T00:00:00.1234Z", "2024-01-01T00:00:00,1234Z",
		"2024-01-01T00:00:00+24:00", "2024-01-01T00:00:00-24:00", "2024-01-01T00:00:00+01:60",
		"2024-01-01T00:00:00-00:00", "2024-01-01 00:00:00Z", "2024-01-01t00:00:00z",
	} {
		if got := timeParseInstant(&object.String{Value: text}).Inspect(); got != "Err(invalid_time)" {
			t.Errorf("%q: %s", text, got)
		}
	}
}

func FuzzTimeOffset(f *testing.F) {
	f.Add(int64(0), int16(0))
	f.Add(int64(-1), int16(540))
	f.Add(int64(-62135596800), int16(1))
	f.Add(int64(253402300799), int16(-1))
	f.Fuzz(func(t *testing.T, seconds int64, minutes int16) {
		n := integerValue(seconds)
		text, ok := timeFormatInstant(n, integerValue(int64(minutes))).(*object.Result).Get()
		if !ok {
			return
		}
		parsed, valid := timeParseInstant(text).(*object.Result).Get()
		if !valid || parsed.(*object.Integer).Value != seconds {
			t.Fatal(seconds, minutes, text, parsed)
		}
	})
}
