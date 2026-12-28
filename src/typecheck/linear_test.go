package typecheck_test

import (
	"strings"
	"testing"
)

const linearAPI = `
struct Open {}
struct Closed { id: i64 }
linear struct Handle<S> { id: i64 }
fn open() -> Handle<Open> { Handle { id: 42 } }
fn close(h: Handle<Open>) -> Closed { Closed { id: h.id } }
`

func TestLinearOwnership(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let h = open(); close(h)`, "Closed"},
		{`let h = open(); let next = h; close(next).id`, "i64"},
		{`fn forward<S>(h:Handle<S>)->Handle<S>{h}; close(forward<Open>(open()))`, "Closed"},
		{`fn pass(h:Handle<Open>){return h}; close(pass(open()))`, "Closed"},
		{`fn finish(h:Handle<Open>, b:Bool){if b{return close(h)}; close(h)}; finish(open(), false)`, "Closed"},
		{`fn choose(h:Handle<Open>, b:Bool){if b { close(h) } else { close(h) }}; choose(open(),true)`, "Closed"},
		{`fn choose(h:Handle<Open>, b:Bool){if b {0} else {return close(h).id}; close(h).id}; choose(open(),true)`, "i64"},
		{`fn spin(){spin()}; fn wait(h:Handle<Open>){while spin() {}}; ()`, "Unit"},
		{`fn choose(h:Handle<Open>, b:Bool){close(if b {h} else {h})}; choose(open(),true)`, "Closed"},
		{`fn choose(h:Handle<Open>, b:Bool){match b{true=>close(h),false=>close(h)}}; choose(open(),true)`, "Closed"},
		{`fn attempt(h:Handle<Open>, x:Option<i64>)->Option<i64>{close(h); some(x?)}; attempt(open(),none())`, "Option<i64>"},
		{`fn attempt(h:Handle<Open>)->Result<i64,String>{let n=ok(42)?; close(h); ok(n)}; attempt(open())`, "Result<i64,String>"},
		{`fn attempt(x:Option<i64>)->Option<i64>{let n=x?; let h=open(); close(h); some(n)}; attempt(none())`, "Option<i64>"},
		{`let h=open(); for i in range(2){let inner=open(); close(inner); continue}; close(h)`, "Closed"},
		{`while true {let h=open(); close(h); break}`, "Unit"},
		{`outer: for i in range(2){let h=open(); for j in range(2){break}; close(h); continue outer}`, "Unit"},
		{`linear struct Token{}; fn finish(t:Token){let Token{}=t; ()}; finish(Token{})`, "Unit"},
		{`let linear = 4; linear+linear`, "i64"},
		{`affine struct Other{}; let ignored=Other{}; close(open())`, "Closed"},
		{`fn spin(){spin()}; fn attempt(h:Handle<Open>)->Option<i64>{spin()?}; ()`, "Unit"},
		{`fn spin(){spin()}; fn diverge(h:Handle<Open>){spin()}; ()`, "Unit"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, linearAPI+tc.source, tc.want) })
	}
}

func TestLinearRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let h = open(); ()`, "h not consumed or transferred before end of submission"},
		{`let h = open(); let h = open(); close(h)`, "h not consumed"},
		{`let h = open(); let next = h; ()`, "next not consumed"},
		{`fn abandon(h:Handle<Open>){()}`, "h not consumed or transferred before function fallthrough"},
		{`fn abandon(){let local=open(); ()}`, "local not consumed"},
		{`fn abandon(h:Handle<Open>){h; ()}`, "discarded linear value"},
		{`open(); ()`, "discarded linear value"},
		{`return open()`, "discarded linear value"},
		{`let h = open(); close(h); close(h)`, "already moved"},
		{`let h = open(); let next=h; close(next); close(h)`, "already moved"},
		{`fn dup(h:Handle<Open>){close(h); h}`, "already moved"},
		{`fn pass(h:Handle<Open>){h}; pass(open()); ()`, "discarded linear value"},
		{`fn early(h:Handle<Open>,b:Bool){if b{return 0}; close(h).id}`, "before return"},
		{`fn early(h:Handle<Open>,b:Bool){if b{return open()}; h}`, "before return"},
		{`fn early(h:Handle<Open>,x:Option<i64>)->Option<i64>{let n=x?; close(h); some(n)}`, "before ? failure return"},
		{`fn early(h:Handle<Open>,x:Result<i64,String>)->Result<i64,String>{let n=x?; close(h); ok(n)}`, "before ? failure return"},
		{`fn early(h:Handle<Open>)->Option<i64>{none()?; close(h); some(1)}`, "before ? failure return"},
		{`fn maybe(h:Handle<Open>,b:Bool){if b {close(h)}; ()}`, "one branch"},
		{`fn maybe(h:Handle<Open>,b:Bool){match b {true => close(h).id, false => 0}}`, "one branch"},
		{`fn maybe(h:Handle<Open>,b:Bool){b || (close(h).id == 0)}`, "one branch"},
		{`fn read(t:Tensor<i64>,h:Handle<Open>){t[h.id]}`, "one branch"},
		{`let first=open(); let second=open(); ()`, "linear value first not consumed"},
		{`fn choose(a:Handle<Open>, b:Handle<Open>, flag:Bool){if flag { close(a) } else { close(b) }}`, "linear value a left unconsumed"},
		{`let h=open(); [[1]][2,close(h).id]`, "one branch"},
		{`let h=open(); [[1]][2][close(h).id:]`, "one branch"},
		{`let h=open(); match true {true if close(h).id==0 => 1, _ => 2}`, "loop or guard"},
		{`linear struct Token{}; let t=Token{}; let Token{}=t; let Token{}=t; ()`, "already moved"},
		{`fn maybe(b:Bool){if b{let h=open(); ()}; ()}`, "one branch"},
		{`let h=open(); for i in range(0){close(h)}`, "loop or guard"},
		{`let h=open(); while true{break}; ()`, "h not consumed"},
		{`for i in range(2){let h=open(); ()}`, "loop back edge"},
		{`while true{let h=open(); break}`, "before break"},
		{`for i in range(2){let h=open(); continue}`, "before continue"},
		{`outer: for i in range(2){let h=open(); for j in range(2){break outer}; close(h)}`, "before break"},
		{`fn early(h:Handle<Open>){for i in range(2){return 1}; close(h).id}`, "before return"},
		{`fn take(h:Handle<Open>,i:i64){close(h); i}; fn early(x:Option<i64>)->Option<i64>{some(take(open(),x?))}`, "not delivered to callee"},
		{`fn take(h:Handle<Open>,i:i64){close(h); i}; fn early(h:Handle<Open>,b:Bool){take(h,if b{return 0}else{1})}`, "not delivered to callee"},
		{`fn later(lazy n:i64){n}; later(if true {let lost=open(); 0}else{1})`, "before lazy argument"},
		{`let h=open(); fn stash(){if false {h.id} else {0}}; close(h)`, "cannot be captured"},
		{`fn stash(h:Handle<Open>){fn(){close(h)}}`, "captured"},
		{`fn ignore<T>(x:T){()}; ignore(open())`, "unsupported escape"},
		{`let handles=[open()]`, "cannot store"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, linearAPI+tc.source, tc.want) })
	}
}

func TestUnusedAffineVersusLinear(t *testing.T) {
	const example = `fn unused(h: Handle<Open>) { () }; unused(open())`
	checkType(t, strings.Replace(linearAPI, "linear struct", "affine struct", 1)+example, "Unit")
	reject(t, linearAPI+example, "linear value h not consumed")
}
