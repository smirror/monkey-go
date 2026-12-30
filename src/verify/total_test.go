package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

const listType = `enum List { Nil, Cons(i64, List) }; `

func checkTotalSource(t *testing.T, source string) error {
	t.Helper()
	r := engine.AnalyzeTypes("total.mk", source)
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	return verify.CheckTotal(r, "f")
}

func TestTotalStructuralDescent(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"nested patterns and alias", listType + `fn f(xs:List)->i64 {
			match xs {
				List.Nil => 0, List.Cons(_,List.Nil) => 1,
				List.Cons(_,List.Cons(_,xs)) => { let rest = xs; 2 + f(rest) },
			}
		}`},
		{"two subtrees", `enum Tree { Leaf, Pair(Tree,Tree) }
			fn f(t:Tree)->i64 { match t { Tree.Leaf=>1, Tree.Pair(l,r)=>f(l)+f(r) } }`},
		{"second parameter", listType + `fn f(acc:i64,xs:List)->i64 {
			match xs { List.Nil=>acc, List.Cons(x,tail)=>f(acc+x,tail) }
		}`},
		{"projection", `struct Node {next:Option<Node>}
			fn f(n:Node)->i64 { match n.next {None=>1, Some(next)=>1+f(next)} }`},
		{"destructure", `struct Node {next:Option<Node>}
			fn f(n:Node)->i64 { let Node{next}=n; if let Some(t)=next { f(t) } else { 0 } }`},
		{"checked callee and constructors", listType + `fn copy(xs:List)->List {
			match xs { List.Nil=>List.Nil, List.Cons(n,t)=>List.Cons(n,copy(t)) }
		}
		fn f(xs:List) { (copy(xs), Option.Some(copy(xs))) }`},
		{"use resolved function not latest spelling", `fn helper(){42}; fn f(){helper()}; fn helper()->i64{helper()}`},
		{"arithmetic safety is separate", `fn f(x:i64){1/x}`},
		{"record and builtin", `struct Item { n:Option<i64> }; fn f(x:i64){return Item{n:some(-x)}}`},
		{"early return", `fn f(x:i64)->i64 { if x==0 {return 1}; x }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkTotalSource(t, tc.source); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTotalUnknown(t *testing.T) {
	const decrease = "decreases structurally"
	for _, tc := range []struct{ name, source, reason string }{
		{"bare binder", listType + `fn f(xs:List)->i64 {match xs {whole=>f(whole)}}`, decrease},
		{"rebuilt argument", listType + `fn f(xs:List)->i64 {
			match xs { List.Nil=>0, List.Cons(n,t)=>f(List.Cons(n,t)) }
		}`, decrease},
		{"rebuilt subject", listType + `fn f(xs:List)->i64 {
			match List.Cons(1,xs) { List.Nil=>0, List.Cons(_,t)=>f(t) }
		}`, decrease},
		{"shadowed tail", listType + `fn f(xs:List)->i64 {
			match xs { List.Nil=>0, List.Cons(_,t)=>{let t=xs; f(t)} }
		}`, decrease},
		{"wrong parameter", listType + `fn f(a:List,b:List)->i64 {
			match a { List.Nil=>0, List.Cons(_,t)=>f(a,t) }
		}`, decrease},
		{"no common parameter", listType + `fn f(a:List,b:List)->i64 {
			match a { List.Cons(_,t)=>f(t,List.Cons(0,b)),
				List.Nil=>match b { List.Nil=>0, List.Cons(_,t)=>f(List.Cons(0,a),t) } }
		}`, decrease},
		{"guard", listType + `fn f(xs:List)->Bool {
			match xs { List.Cons(_,t) if f(xs)=>f(t), _=>true }
		}`, decrease},
		{"numeric countdown", `fn f(n:u8)->u8{if n==0 {0} else {f(n-1)}}`, decrease},
		{"mutual", `fn f(n:i64)->i64{g(n)}; fn g(n:i64)->i64{f(n)}`, "mutual recursion"},
		{"method", `struct T{x:i64}; method T.spin(self)->i64{self.spin()}; fn f(t:T){t.spin()}`, "method call"},
		{"callback shadows function", `fn g(n:i64){n}; fn f(g:fn(i64)->i64){g(1)}`, "indirect"},
		{"function alias", `fn g(){1}; fn f(){let h=g; h()}`, "indirect"},
		{"transitive partial callee", `fn loop(n:i64)->i64{loop(n)}; fn via(n:i64){loop(n)}; fn f(){via(42)}`, decrease},
		{"shadowed builtin", `fn some(x:i64)->i64{some(x)}; fn f(){some(1)}`, decrease},
		{"partial in argument", `fn loop()->i64{loop()}; fn ignore(n:i64){42}; fn f(){ignore(loop())}`, decrease},
		{"restricted callee", `fn g(n:i64)->i64 requires {n>0} {1/n}; fn f(){g(0)}`, "precondition"},
		{"unreachable", `fn f(n:i64)->i64{if false { f(n) } else {0}}`, decrease},
		{"lazy", `fn f(lazy x:i64){x}`, "eager"},
		{"mutation", `fn f(x:i64){let mut y=x; y+=1; y}`, "immutable"},
		{"generic", `fn f<T>(x:T)->T{x}`, "monomorphic"},
		{"partial in record", `struct R {x:i64}; fn f()->i64 { R{x:f()}.x }`, decrease},
		{"partial in condition", `fn f()->Bool { if f() {true} else {false} }`, decrease},
		{"partial match subject", `fn f(x:Bool)->Bool { match f(x) {true=>false,false=>true} }`, decrease},
		{"partial destructuring source", `fn f()->Tuple<i64,i64>{let (x,y)=f(); (y,x)}`, decrease},
		{"mutable destructuring", `fn f(){let mut (x,y)=(1,2); x+y}`, "mutable destructuring"},
		{"nonlocal write", `let mut n=0; fn f(){n+=1}`, "assignment"},
		{"local closure", `fn f(){let g=fn(x:i64){x}; g(1)}`, "unsupported expression"},
		{"associated constant", `struct T{x:i64}; impl T{const N=1}; fn f(){T.N}`, "expected a record field"},
		{"associated function", `struct T{x:i64}; impl T{make()->T{T{x:1}}}; fn f(){T.make()}`, "method call"},
		{"capture", `let mut n=1; fn f(){n}`, "nonlocal"},
		{"effects", `fn g(){print(1)}; fn f(){g()}`, "builtin"},
		{"loop", `fn f(){while true {}; 0}`, "while"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkTotalSource(t, tc.source)
			if err == nil {
				t.Fatalf("accepted %s; want %s", tc.source, tc.reason)
			}
			if !strings.HasPrefix(err.Error(), "total.mk:") {
				t.Fatalf("missing location: %v", err)
			}
			if !strings.Contains(err.Error(), "termination unknown:") || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("want unknown (%s), got %v", tc.reason, err)
			}
		})
	}
}

func TestTotalRequiresCheckedDeclaration(t *testing.T) {
	for _, source := range []string{`fn f(x:Bool){match x {true=>1}}`, `let mut f=fn(){1}`, `fn other(){1}`} {
		if err := verify.CheckTotal(engine.AnalyzeTypes("total.mk", source), "f"); err == nil {
			t.Errorf("accepted %s", source)
		}
	}
}
