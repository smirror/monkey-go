package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestRadixLiteralValuesAndSpans(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
	}{
		{"0x2a", 42}, {"0X_2A", 42}, {"0b10_1010", 42}, {"0B101010", 42}, {"0o52", 42}, {"0O_52", 42}, {"0", 0}, {"1_000_000", 1000000},
	} {
		p := parseLocatedProgram(t, tc.source)
		n := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IntegerLiteral)
		if n.Value != tc.want || n.TokenLiteral() != tc.source {
			t.Fatal(tc.source, n)
		}
		checkSpanText(t, n.Span(), tc.source)
	}
	for _, source := range []string{
		"0xffff_ffff_ffff_ffff_ffff_ffff_ffff_ffff",
		"0b" + strings.Repeat("1", 128),
		"0o3" + strings.Repeat("7", 42),
		"340_282_366_920_938_463_463_374_607_431_768_211_455",
	} {
		p := parseLocatedProgram(t, source)
		n := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.WideIntegerLiteral)
		if n.Magnitude != "340282366920938463463374607431768211455" {
			t.Fatal(source, n.Magnitude)
		}
		checkSpanText(t, n.Span(), source)
	}
}

func TestLeadingZeroIntegerDiagnostics(t *testing.T) {
	wide := "03" + strings.Repeat("7", 42)
	for _, tt := range []struct{ source, literal, hint string }{
		{"010", "010", "'0o10' for octal or '10' for decimal"},
		{"-0_10", "0_10", "'0o10' for octal or '10' for decimal"},
		{"00", "00", "Use '0'"},
		{"const n = 07_77", "07_77", "'0o777'"},
		{"match x { 052 => 42, _ => 0 }", "052", "'0o52'"},
		{`f"{010}"`, "010", "'0o10'"},
		{"type T Tensor<i64,010>", "010", "'0o10'"},
		{"Tensor.narrow<Tensor<i64,01>>(x)", "01", "'0o1'"},
		{"let x:u128 = " + wide, wide, "'0o" + wide[1:] + "'"},
		{"0_09", "0_09", "Use '9' for decimal"},
	} {
		t.Run(tt.source, func(t *testing.T) {
			p := New(lexer.New(tt.source))
			p.ParseProgram()
			got := p.Diagnostics()
			if len(got) != 1 || !strings.Contains(got[0].Message, tt.hint) {
				t.Fatalf("want %q, got %+v", tt.hint, got)
			}
			checkSpanText(t, got[0].Span, tt.literal)
		})
	}
}

func TestInvalidRadixAndSeparatorSpellings(t *testing.T) {
	for _, source := range []string{
		"0x", "0b", "0o", "0xGG", "0b102", "0o8", "08", "1__2", "1_", "0x__2", "0x2_",
		"0xffffffffffffffffffffffffffffffff_", "0x1" + strings.Repeat("0", 32),
		"0b1" + strings.Repeat("0", 128), "1_.2", "1.2_", "1e_2", "1e2_",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatal("accepted malformed literal", source)
		}
	}
}
