package builtin

import (
	"monkey-go/src/object"
	"strings"
	"time"
)

func timeParseDate(args ...object.Object) object.Object {
	text, failure := inputText(args[0])
	if failure != nil {
		return failure
	}
	if len(text) != len(time.DateOnly) {
		return dataError("invalid_date")
	}
	d, err := time.Parse(time.DateOnly, text)
	if err != nil || d.Year() < 1 {
		return dataError("invalid_date")
	}
	y, m, day := d.Date()
	return Ok(&object.Tuple{Elements: []object.Object{
		integerValue(int64(y)), integerValue(int64(m)), integerValue(int64(day)),
	}})
}

func timeParseInstant(args ...object.Object) object.Object {
	text, failure := inputText(args[0])
	if failure != nil {
		return failure
	}
	if len(text) != 20 && len(text) != 25 {
		return dataError("invalid_time")
	}
	if strings.HasSuffix(text, "+00:00") {
		text = strings.TrimSuffix(text, "+00:00") + "Z"
	}
	t, err := time.ParseInLocation(time.RFC3339, text, time.UTC)
	if err != nil || !canonicalTime(t, text) {
		return dataError("invalid_time")
	}
	return Ok(integerValue(t.Unix()))
}

// Go also accepts forms outside the whole-second profile, including +24:00.
func canonicalTime(t time.Time, text string) bool {
	_, offset := t.Zone()
	if t.Year() < 1 || !validOffset(int64(offset/60)) {
		return false
	}
	return t.Format(time.RFC3339) == text
}

func validOffset(minutes int64) bool {
	return minutes > -1440 && minutes < 1440
}

func timeFormatInstant(args ...object.Object) object.Object {
	seconds, validSeconds := args[0].(*object.Integer)
	minutes, validMinutes := args[1].(*object.Integer)
	if !validSeconds || !validMinutes {
		return runtimeError("timeFormatInstant requires two i64 arguments")
	}
	if !validOffset(minutes.Value) {
		return dataError("invalid_offset")
	}
	zone := time.FixedZone("", int(minutes.Value)*60)
	t := time.Unix(seconds.Value, 0).In(zone)
	if t.Year() < 1 || t.Year() > 9999 {
		return dataError("overflow")
	}
	return Ok(&object.String{Value: t.Format(time.RFC3339)})
}
