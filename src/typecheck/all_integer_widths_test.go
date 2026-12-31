package typecheck_test

import "testing"

func TestWideIntegerTypeContexts(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x:i8=-128; x", "i8"},
		{"let x:i16=-32768; x", "i16"},
		{"let x:u16=65535; x", "u16"},
		{"let x:u64=18446744073709551615; x", "u64"},
		{"let x:i128=-170141183460469231731687303715884105728; x", "i128"},
		{"let x:u128=340282366920938463463374607431768211455; x", "u128"},
		{"-9223372036854775808", "i64"},
		{"let x:f64=18446744073709551616; x", "f64"},
		{"let x:u128=18446744073709551616; x+18446744073709551616", "u128"},
		{"let x:u128=18446744073709551616; 18446744073709551616+x", "u128"},
		{"let x:u64=18446744073709551615; x==18446744073709551615", "Bool"},
		{"u128(340282366920938463463374607431768211455)", "u128"},
		{"u64(\"18446744073709551615\")", "u64"},
		{"f32(18446744073709551615)", "f32"},
		{"let x:u128=18446744073709551616; match x{18446744073709551616=>1,_=>0}", "i64"},
		{"const x:i128=170141183460469231731687303715884105727; const y=x-1; y", "i128"},
		{"let a:Array<u128>=[18446744073709551616]; a", "Array<u128>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	for _, tc := range []struct{ source, want string }{
		{"9223372036854775808", "integer literal out of range for i64"},
		{"let x:i8=128", "integer literal out of range for i8"},
		{"let x:i16=-32769", "integer literal out of range for i16"},
		{"let x:u16=65536", "integer literal out of range for u16"},
		{"let x:u64=18446744073709551616", "integer literal out of range for u64"},
		{"let x:i128=170141183460469231731687303715884105728", "integer literal out of range for i128"},
		{"let x:i128=-170141183460469231731687303715884105729", "integer literal out of range for i128"},
		{"let x:u128=-1", "integer literal out of range for u128"},
		{"let x:f64=18446744073709551615", "not exactly representable as f64"},
		{"let x:u128=340282366920938463463374607431768211455; const y=x+1", "previously declared constants"},
		{"const x:u128=340282366920938463463374607431768211455; const y=x+1", "constant evaluation: integer overflow"},
		{"let x:u64=1; match x{18446744073709551616=>1,_=>0}", "unreachable or incompatible"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
