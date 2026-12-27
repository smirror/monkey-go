package formatter

import (
	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"testing"
)

func TestFormat(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"let r=`^\\p{Han}+$`;let s=`a\n  b`", "let r = `^\\p{Han}+$`; let s = `a\n  b`"},
		{`let s=f"\u{7b}{1+2}\x7D"`, `let s = f"\u{7b}{1 + 2}\x7D"`},
		{"", ""}, {" \n\t", "\n"}, {"let x=1+2*3;  x - - 2 ", "let x = 1 + 2 * 3; x - -2"},
		{"let a = [ 1,2 ,3 ];a [ 1 : - 1 ]", "let a = [1, 2, 3]; a[1:-1]"},
		{"let xs = [1, 2,]; f(1, 2,);", "let xs = [1, 2,]; f(1, 2,);"},
		{"let m=[1,2;3,4,]; f<i64,String,>(m,)", "let m = [1, 2; 3, 4,]; f<i64, String,>(m,)"},
		{"fn<T, U,>(x: T, y: U,) -> T { x }", "fn<T, U,>(x: T, y: U,) -> T { x }"},
		{"let x: Tensor<i64, 3,> = value", "let x: Tensor<i64, 3,> = value"},
		{"interface R { f(self, n: i64,) -> i64, }", "interface R { f(self, n: i64,) -> i64, }"},
		{"let x:i64 ?=?body ?+get(?xs,?i) ? ?", "let x: i64? = ?body? + get(?xs, ?i)??"},
		{"fn f(){return ?body}", "fn f() { return ?body }"},
		{"!?flag||x ?&&(?other)", "!?flag || x? && (?other)"},
		{"let h:{String : [i64]}={\"x\":[1,2]}", "let h: {String: [i64]} = {\"x\": [1, 2]}"},
		{"fn f(x:i64)->i64\n requires{x> - 2} // bound\n ensures(r){r==x} {x}\n", "fn f(x: i64) -> i64\nrequires { x > -2 } // bound\nensures(r) { r == x } { x }\n"},
		{"let xs:Array<Option<i64>>=[]", "let xs: Array<Option<i64>> = []"},
		{"let xs:Array<Option<i64,>>=[]", "let xs: Array<Option<i64,>> = []"},
		{"let xs:Array<i64,>=[]", "let xs: Array<i64,> = []"},
		{"let xs:Array<Option<i64>> =[]", "let xs: Array<Option<i64>> = []"},
		{"id<Array<Option<i64>>>(xs)", "id<Array<Option<i64>>>(xs)"},
		{"(make())<String>(x);fs[0]<i64,>(1)", "(make())<String>(x); fs[0]<i64,>(1)"},
		{"[one()<x,y>(0)]", "[one() < x, y > (0)]"},
		{"pair(one()<x,y>(0))", "pair(one() < x, y > (0))"},
		{"pair(a[0]<x,y>(0))", "pair(a[0] < x, y > (0))"},
		{"make()<i64,Bool,>(42,true)", "make()<i64, Bool,>(42, true)"},
		{"id <i64>(42);make() <x>(y)", "id < i64 > (42); make() < x > (y)"},
		{"fn id <T>(x:T){x};let a:Array <i64>=[1]", "fn id<T>(x: T) { x }; let a: Array<i64> = [1]"},
		{"let xs:Array<Option<i64> > =[]", "let xs: Array<Option<i64>> = []"},
		{"let mut x=8;x>>=1", "let mut x = 8; x >>= 1"},
		{"f<T>(x)+a>>1", "f<T>(x) + a >> 1"},
		{"f < a > (b)", "f < a > (b)"},
		{"fn f<T:Read>(p:T)->i64{p . read( )}", "fn f<T: Read>(p: T) -> i64 { p.read() }"},
		{"  // note\r\nfn f (x ) {\r\n\t x+1   \r\n}\r\n", "// note\r\nfn f(x) {\r\n    x + 1\r\n}\r\n"},
		{"fn f(x){\r  \nreturn  x\r}", "fn f(x) {\r  \n    return x\r}"},
		{"let s=\"hé //  2\\n\";/* x /* y */ z */s", "let s = \"hé //  2\\n\"; /* x /* y */ z */ s"},
		{`let s=f"v={1+ 2:04} and {f"{3}"}"`, `let s = f"v={1 + 2:04} and {f"{3}"}"`},
		{`print(f"{ {"key":42}.len() }")`, `print(f"{ {"key": 42}.len()}")`},
		{`print(f"{1} + { {"key":42}.len() }")`, `print(f"{1} + { {"key": 42}.len()}")`},
		{"macro bind(n:ident,v:expr){let n=v}", "macro bind(n: ident, v: expr) { let n = v }"},
		{"macro inc(x)quote{unquote(x)+1}", "macro inc(x) quote { unquote(x) + 1 }"},
		{"let twice=macro(x){x+x};twice(21)", "let twice = macro(x) { x + x }; twice(21)"},
		{"while true{\nbreak\n1\n}", "while true {\n    break\n    1\n}"},
		{"if a{1}else if let Some(x)=b{x}else{0}", "if a { 1 } else if let Some(x) = b { x } else { 0 }"},
		{"if let Some(x)=v{print(x)}else{print(0)}", "if let Some(x) = v { print(x) } else { print(0) }"},
		{"match x{true=>{1},false=>{2}}", "match x { true => { 1 }, false => { 2 } }"},
		{"interface R{\na(self)->i64,\nb(self)->i64\n}", "interface R {\n    a(self) -> i64,\n    b(self) -> i64\n}"},
		{"struct P{n:i64};P{n:42}", "struct P { n: i64 }; P { n: 42 }"},
		{"xs.map(fn(x){\nx *  2\n})", "xs.map(fn(x) {\n    x * 2\n})"},
	} {
		out, d := Format("a.mk", tc.in)
		if len(d) != 0 || out != tc.want {
			t.Errorf("%q: %q, want %q (%v)", tc.in, out, tc.want, d)
			continue
		}
		checkStable(t, tc.in, out)
	}
}

func checkStable(t *testing.T, in, out string) {
	t.Helper()
	if again, d := Format("b.mk", out); len(d) != 0 || again != out {
		t.Fatalf("unstable %q => %q => %q (%v)", in, out, again, d)
	}
	before := parser.New(lexer.New(in)).ParseProgram()
	after := parser.New(lexer.New(out)).ParseProgram()
	if before.String() != after.String() {
		t.Fatalf("changed AST for %q => %q", in, out)
	}
}

func TestFormatKeepsBadSource(t *testing.T) {
	for _, src := range []string{"let = 1", "fn f( {", "1 + /*", `f"{x"`, "let x=? body"} {
		got, d := Format("invalid.mk", src)
		if got != src {
			t.Fatalf("rewrote invalid input %q as %q", src, got)
		}
		if len(d) == 0 || d[0].Span.Source.Name != "invalid.mk" {
			t.Fatal(src, got, d)
		}
	}
}

func TestTokenGuard(t *testing.T) {
	for _, pair := range [][2]string{{"1 . 2", "1.2"}, {"1// x\n2", "1// y\n2"}, {"P\n{}", "P {}"}, {`"\\n"`, `"\n"`}} {
		if sameTokens(pair[0], pair[1]) {
			t.Fatal(pair)
		}
	}
}

func FuzzFormat(f *testing.F) {
	for _, src := range []string{"1 - -2", "f \"  // hi\"", "/*a*/ true", "let m=macro(x){x+x};m(21)", "if let Some(x)=p{x}", `f"{1+2:05}"`, "1\r \n2"} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out, d := Format("fuzz.mk", src)
		if len(d) != 0 {
			if out != src {
				t.Fatal("changed invalid source")
			}
			return
		}
		checkStable(t, src, out)
	})
}
