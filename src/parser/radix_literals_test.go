package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestRadixLiteralValuesAndSpans(t *testing.T) {
	for _,tc:=range []struct{source string; want int64}{
		{"0x2a",42},{"0X_2A",42},{"0b10_1010",42},{"0B101010",42},{"0o52",42},{"052",42},{"0_52",42},{"1_000_000",1000000},
	} {
		p:=parseLocatedProgram(t,tc.source)
		n:=p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IntegerLiteral)
		if n.Value!=tc.want || n.TokenLiteral()!=tc.source {t.Fatal(tc.source,n)}
		checkSpanText(t,n.Span(),tc.source)
	}
	for _,source:=range []string{
		"0xffff_ffff_ffff_ffff_ffff_ffff_ffff_ffff",
		"0b"+strings.Repeat("1",128),
		"0o3"+strings.Repeat("7",42),
		"340_282_366_920_938_463_463_374_607_431_768_211_455",
	} {
		p:=parseLocatedProgram(t,source)
		n:=p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.WideIntegerLiteral)
		if n.Magnitude!="340282366920938463463374607431768211455" {t.Fatal(source,n.Magnitude)}
		checkSpanText(t,n.Span(),source)
	}
}

func TestInvalidRadixAndSeparatorSpellings(t *testing.T) {
	for _,source:=range []string{
		"0x","0b","0o","0xGG","0b102","0o8","08","1__2","1_","0x__2","0x2_",
		"0xffffffffffffffffffffffffffffffff_","0x1"+strings.Repeat("0",32),
		"0b1"+strings.Repeat("0",128),"1_.2","1.2_","1e_2","1e2_",
	} {
		p:=New(lexer.New(source));p.ParseProgram()
		if len(p.Errors())==0 {t.Fatal("accepted malformed literal",source)}
	}
}
