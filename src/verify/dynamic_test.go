package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

const dispatchPrelude = `interface R{read(self)->i64};struct P{x:i64};struct Q{x:i64};impl P:R{read(self){self.x}};impl Q:R{read(self){self.x+1}};fn use(r:dyn R)->i64{r.read()};`

func TestDynamicDispatchProof(t *testing.T) {
	for source, want := range map[string]verify.Status{
		`fn f(x:i64){let r:dyn R=P{x:x};r.read()==x}`:                                             verify.Verified,
		`fn f(x:i64){use(P{x:x})==x}`:                                                             verify.Verified,
		`fn f(x:i64){use(Q{x:x})>x}`:                                                              verify.Failed,
		`fn get<T:R>(x:T)->i64{x.read()};fn f(){let r:dyn R=Q{x:41};get(r)==42}`:                  verify.Verified,
		`fn pack<T:R>(x:T)->dyn R{x};fn f(x:i64){let r=pack(P{x:x});r.read()==x}`:                 verify.Verified,
		`fn f(b:Bool){let a:dyn R=P{x:42};let z:dyn R=Q{x:41};let v=if b{a}else{z};v.read()==42}`: verify.Verified,
		`fn f(b:Bool){let a:dyn R=P{x:42};let z:dyn R=Q{x:40};let v=if b{a}else{z};v.read()==42}`: verify.Failed,
		`fn f(x:i64){let unused:dyn R=Q{x:x};use(P{x:x})==x}`:                                     verify.Verified,
	} {
		t.Run(source, func(t *testing.T) {
			q := build(t, dispatchPrelude+source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, want)
		})
	}
}

func TestDynamicIntersectionProof(t *testing.T) {
	const extra = `interface W{write(self)->i64}; impl P:W{write(self){self.x}};`
	for source, want := range map[string]verify.Status{
		`fn f(x:i64){let r:dyn (R+W)=P{x:x};r.read()==r.write()}`:                verify.Verified,
		`fn f(){let q:dyn R=Q{x:2};let r:dyn (R+W)=P{x:42};r.write()==q.read()}`: verify.Failed,
	} {
		q := build(t, dispatchPrelude+extra+source, verify.Options{Function: "f", Prove: true})
		checkQuery(t, q, want)
	}
}

func TestNamedCompositionProof(t *testing.T) {
	const source = `interface R{read(self)->i64};interface A{add(self,n:i64)->i64};interface RA{R,A};
struct Cell{x:i64};impl Cell:RA{read(self){self.x} add(self,n){self.x+n}};
fn f(){let a:dyn RA=Cell{x:40};a.add(2)==a.read()+2}`
	checkQuery(t, build(t, source, verify.Options{Function: "f", Prove: true}), verify.Verified)
}

func TestRejectMixedDynamicLayouts(t *testing.T) {
	for _, source := range []string{`fn f(v:dyn R){let w:dyn R=P{x:1};v==w}`, `struct Outer{v:dyn R};fn f(x:Outer){use(P{x:42})}`} {
		checked := engine.AnalyzeTypes("dyn.mk", dispatchPrelude+`let known:dyn R=P{x:42};`+source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.Build(checked, verify.Options{Function: "f"}); err == nil || !strings.Contains(err.Error(), "dynamic input") {
			t.Fatal(err)
		}
	}
}
