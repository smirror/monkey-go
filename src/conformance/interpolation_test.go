package conformance

import (
	"strings"
	"testing"
)

func TestScalarFormat(t *testing.T) {
	checkValue(t, `let n=42; (n.format("04x"), f"{n:b}/{n:o}/{n:d}/{n:4X}")`, "(002a, 101010/52/42/  2A)")
	checkValue(t, `let n:u128=340282366920938463463374607431768211455;let i:i8=-12;f"{n:X} {i:05d} {(-12):05x}"`,
		"FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF -0012 -000c")
	checkValue(t, `let x:f32=3.125; f"{x:.2f} {(-0.0):06.2f} {1.0:f} {true} {false.format("")}"`,
		"3.12 -00.00 1.000000 true false")
	checkValue(t, `f"|{"猫🌱":4s}|{"é":3s}|{"ab":1s}|"`, "|  猫🌱| e\u0301|ab|")
	checkValue(t, `let x=0.125;f"{x}"==string(x)`, "true")
	checkValue(t, `42.format("4096d").len()`, "4096")
	checkValue(t, `1.0.format(".100f").len()`, "102")
}

func TestInterpolationSyntax(t *testing.T) {
	checkValue(t, `(f"{{literal}}", f"{{{42}}}", "{42}", f"\"{42}\"\n\\")`, "({literal}, {42}, {42}, \"42\"\n\\)")
	checkValue(t, `f"雪{f"{42:04x}"} {{ {"}"} {if true {1} else {2}} }}"`, "雪002a { } 1 }")
	checkValue(t, `f"{ {"a":2}.get("a").unwrapOr(0) } { "abc"[1:] /* :} */ }"`, "2 bc")
	checkValue(t, `f"{match some(2) { Some(v) => v, None => 0 }}"`, "2")
	checkValue(t, `let f=42;let string=0;let format=fn(x){false};let log=macro(x){f"id={x:02x}"};log(f)`, "id=2a")
}

func TestInterpolationEvaluation(t *testing.T) {
	checkValue(t, `let mut n=0;fn next(){n+=1;n};f"{next()}{next()}{n}"`, "122")
	got := compareChecked(t, `fn note(i:i64){print(i);i};f"{note(1)} {1/0} {note(2)}"`)
	if len(got.Diagnostics) != 1 || got.Stdout != "1\n" {
		t.Fatal(got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
		t.Fatal(got)
	}
}

func TestDisplayMethod(t *testing.T) {
	checkValue(t, `struct Log{format:fn(String)->String}
		let log=Log{format:fn(x){"m"+x}};(log.format("ok"),f"{log:abc}")`, "(mok, mabc)")
	checkValue(t, `struct Point{x:i64}
  method Point.format(self,spec:String)->String{f"{spec}({self.x})"}
  f"{Point{x:2}:p}"`, "p(2)")
	checkValue(t, `interface Display{format(self,spec:String)->String}
  struct P{v:i64}
  impl P:Display{format(self,spec){spec+f"{self.v}"}}
  fn show<T:Display>(x:T){f"{x:value=}"}
  let p=P{v:4};let d:dyn Display=p;(show(p),f"{d:foo}")`, "(value=4, foo4)")
}

func TestInterpolationDiagnostics(t *testing.T) {
	for _, source := range []string{
		`f"{}"`, `f"{:x}"`, `f"{1`, `f"{2}`, `f"bad }"`, `f"{1:{"`, `f"\q{2}"`, `f"{2 3}"`,
		`f"{1:%%}"`, `f"{42:.2d}"`, `f"{42:s}"`, `f"{1:4097d}"`, `f"{1.0:.101f}"`, `"x".format("02s")`,
		`f"{[1]}"`, `1.format()`, `1.format(1)`, `let s="x";1.format(s)`, `format(1,"d")`, `string([1])`,
		`struct X{a:i64};method X.format(self,s:String){self.a};f"{X{a:1}}"`,
	} {
		got := compareChecked(t, "print(0);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("unexpected execution: %s %+v", source, got)
		}
	}
	got := compareChecked(t, `f"雪{42:.2f}"`)
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].Column != 7 {
		t.Fatal(got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, "does not match") {
		t.Fatal(got)
	}
}
