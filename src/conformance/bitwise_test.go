package conformance

import (
	"strings"
	"testing"
)

func TestBitwiseChecked(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"1 | i32(2)", "3"},
		{"let mask:u32=0xFF00; mask >> 8", "255"},
		{"1 | 2 & 6 ^ 3 << 1 + 1", "15"},
		{"let x:i64|String=1|2;x", "3"},
		{"(~0,-3>>1, -2<<2,0<<63)", "(-1, -2, -8, 0)"},
		{"let a:u8=1<<7; (~a, a>>7)", "(127, 1)"},
		{"let a:i8=-128; (a>>7,~a,a|127,a^(-1))", "(-1, 127, -1, 127)"},
		{"const m:u128=~0;const top:u128=1<<127; (m>>127,top^m)", "(1, 170141183460469231731687303715884105727)"},
		{"let a:i128=-1<<127; (a>>64, a>>127, a^a)", "(-9223372036854775808, -1, 0)"},
		{"let a:u128=0xFFFF_FFFF_FFFF_FFFF_FFFF_FFFF_FFFF_FFFF; (a>>64)&0xFFFF", "65535"},
		{"type Bits u8;type Flags Bits;const m:Flags=1<<5;let mut x:Flags=~0;x&=m|2;x^=1;x>>=1;u8(Bits(x))", "17"},
		{"let mut x=7;x&=6;x^=2;x|=1;x<<=3;x>>=1;x", "20"},
		{"let mut a=[2];let mut n=0;fn index(){n+=1;0};fn rhs(){n*=10;a=[99];3};a[index()]<<=rhs();(a,n)", "([16], 10)"},
		{"struct P{x:u8};let mut p=P{x:5};p.x<<=1;p.x", "10"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkValue(t, tc.source, tc.want) })
	}
}

func TestBitwiseFailures(t *testing.T) {
	for _, source := range []string{
		"true & false", "~1.5", "i64(1) | i32(2)", "u8(1) << i64(2)", "type A u8;type B u8;A(1)&B(1)",
		"type A u8;A(1)^u8(1)", "let x:u8=1; x |= 2", "let x:u8=1;x|256", "const x:u8=1<<8", "const x=1<<63",
	} {
		got := compareChecked(t, "print(42);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(source, got)
		}
	}
	for source, want := range map[string]string{
		"1<< -1": "shift count", "1>>64": "shift count", "u8(1)<<8": "shift count",
		"u128(1)>>0xffff_ffff_ffff_ffff_ffff_ffff_ffff_ffff": "shift count",
		"1<<63": "overflow", "let a:i8=-65;a<<1": "overflow", "u128(3)<<127": "overflow",
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, want) {
			t.Fatal(source, got)
		}
	}
}
