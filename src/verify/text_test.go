package verify_test

import (
	"fmt"
	"monkey-go/src/verify"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestUnicodeText(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(s:String){s.len()>=0 && s.split("").len()==s.len()}`, verify.Verified},
		{`fn f(s:String,i:i64){s.get(i)==s.split("").get(i)}`, verify.Verified},
		{`fn f(s:String){s.len()==0}`, verify.Failed},
		{`fn f(s:String){(s+"💠").endsWith("💠") && ("あ"+s).startsWith("あ") && s.contains("")}`, verify.Verified},
		{`fn f(s:String){s.contains("あ")}`, verify.Failed},
		{`fn f(){"Aé猿💠é".len()==6 && "Aé猿💠".get(-1)==some("💠") && "é"[-1]=="é" && "é"[-2]==none()}`, verify.Verified},
		{`fn f(){"é".contains("é")}`, verify.Failed},
		{`fn f(){"💠".len()==4}`, verify.Failed},
		{`fn f(){"".get(0)==none() && "a".get(-9223372036854775808)==none()}`, verify.Verified},
		{`fn f(){"\tÉCOLE　".trim().lower()=="école" && ("él"+"ève").upper()=="ÉLÈVE"}`, verify.Verified},
		{`fn f(){"猫💠".replace("","_")=="_猫_💠_" && "aaa".replace("aa","é")=="éa"}`, verify.Verified},
		{`fn f(){"猫💠".split("")==["猫","💠"] && "--é--".split("--")==["","é",""]}`, verify.Verified},
		{`fn f(){"a".get(1/0)==none()}`, verify.Failed},
		{`fn f(){"é"[1,1/0]==none() && "猫"[0,0]=="猫"}`, verify.Verified},
		{`fn f(){"ß".upper()=="SS"}`, verify.Failed},
		{`fn f(){"".split("").len()==0 && "".split(",")==[""]}`, verify.Verified},
		{`fn danger(n:i64){let x=1/n;""};fn f(){"x".contains(danger(0))}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

// Supply the exact raw bytes at the SMT input boundary, independent of the
// source lexer's handling of malformed text. Check both the Go decoding
// result and a false length claim at that same input.
func TestUnicodeMalformedUnits(t *testing.T) {
	for _, raw := range []string{
		"\xc0\x80\xe0\x9f\xbf\xed\xa0\x80\xf0\x8f\xbf\xbf\xf4\x90\x80\x80",
		"\xff\x80é猿💠\xf0\x90\x80",
	} {
		var bytes strings.Builder
		for i := 0; i < len(raw); i++ {
			fmt.Fprintf(&bytes, " (seq.unit #x%02x)", raw[i])
		}
		for delta, want := range []verify.Status{verify.Verified, verify.Failed} {
			source := fmt.Sprintf(`fn f(s:String){s.len()==%d && s[:]=="%s" && s.get(0)!=some("�") && s.get(-1)==s.split("").last() && s.trim()==s}`, utf8.RuneCountInString(raw)+delta, string([]rune(raw)))
			q := build(t, source, verify.Options{Function: "f", Prove: true})
			q.SMTLIB += fmt.Sprintf("(assert (= %s (seq.++%s)))\n", q.Inputs[0].Symbol, bytes.String())
			checkQuery(t, q, want)
		}
	}
}

func TestSymbolicTextSearch(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(s:String){s!="猫--é----" || s.split("--")==["猫","é","",""]}`, verify.Verified},
		{`fn f(s:String){s!="aaa" || s.split("aa")==["","a"]}`, verify.Verified},
		{`fn f(sep:String){sep!="" || "💠é".split(sep)==["💠","é"]}`, verify.Verified},
		{`fn f(sep:String){sep!="é" || "éaé".split(sep)==["a"]}`, verify.Failed},
		{`fn f(s:String){s!="" || s.split(",").len()==0}`, verify.Failed},
		{`fn f(s:String){s!="aaa" || s.replace("aa","x")=="xa"}`, verify.Verified},
		{`fn f(s:String){"💠".replace("",s)==s+"💠"+s}`, verify.Verified},
		{`fn f(s:String){s!="a" || "aaa".replace(s,"ab")=="ab"}`, verify.Failed},
		{`fn f(s:String){s!="　é　💠 " || s.trim()=="é　💠"}`, verify.Verified},
		{`fn f(s:String){s!="　 \t" || s.trim()==""}`, verify.Verified},
		{`fn f(s:String){s!="　a　" || s.trim()==s}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}
