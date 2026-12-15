package conformance

import "testing"

func TestAssociatedNumericParser(t *testing.T) {
	for source, want := range map[string]string{
		`(i64.parse("42"),i64.parse("bad"),u8.parse("256"),u128.parse("18446744073709551616"),f32.parse("1.25"))`: "(Ok(42), Err(invalid_syntax), Err(overflow), Ok(18446744073709551616), Ok(1.25))",
		`type Byte=u8;type Id=Byte;alias Key=Id;let parse=Key.parse;(parse("42"),parse("-1"))`:                    "(Ok(Id(Byte(42))), Err(overflow))",
		`["1","2x","256"].map(u8.parse)`:        "[Ok(1), Err(invalid_syntax), Err(overflow)]",
		`enum E{parse(String)};E.parse("text")`: "E.parse(text)",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}
