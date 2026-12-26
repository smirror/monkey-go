package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

type proofFiles map[string]string

func (m proofFiles) ReadText(path string) (string, fileio.Failure) {
	if s, ok := m[path]; ok {
		return s, ""
	}
	return "", fileio.NotFound
}

func moduleProof(t *testing.T, body string, want verify.Status) {
	t.Helper()
	src := proofFiles{
		"pair.mk":  `print("never execute");const N=40;interface Read{get(self)->i64};struct Pair<A,B>{a:A,b:B};impl<T> Pair<T,T>:Read{get(self){N+2}};impl Pair<i64,Bool>:Read{get(self){23}};method<T> Pair<T,T>.pick(self)->T{self.a};impl Pair{const Empty:Array<A>=[];size()->i64{Pair<A,B>.Empty.len()} choose<U>(x:U)->U{x}};fn use<T:Read>(x:T)->i64{x.get()};fn id<T>(x:T)->T{x};{"Pair":Pair,"Read":Read,"use":use,"id":id,"base":N}`,
		"re.mk":    `let lib=import("pair.mk");alias Fixed=lib.Pair<i64,i64>;fn via(x:Fixed)->i64{lib.use(x)};{"Fixed":Fixed,"via":via}`,
		"other.mk": `const N=66;fn id<T>(x:T)->i64{N};{"id":id}`,
	}
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: src})
	entry := `let lib=import("pair.mk");let re=import("re.mk");let other=import("other.mk");const N=5;fn use<T:lib.Read>(x:T)->i64{x.get()};`
	checked := s.Analyze("entry.mk", entry+body)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	snapshots := s.CheckedModules()
	clear(src)
	q, err := verify.BuildWithModules(checked, verify.Options{Function: "f", Prove: true}, snapshots)
	if err != nil {
		t.Fatal(err)
	}
	checkQuery(t, q, want)
}

func TestVerifyModuleMembers(t *testing.T) {
	for source, want := range map[string]verify.Status{
		`fn f(x:i64){lib.id<i64>(x)==x && other.id(x)==66 && lib.base+2==42 && N==5}`:      verify.Verified,
		`fn f(p:lib.Pair<i64,i64>){p.pick()==p.a && p.get()==42}`:                          verify.Verified,
		`fn f(p:lib.Pair<Bool,Bool>){lib.use(p)==42 && use(p)==42}`:                        verify.Verified,
		`fn f(p:lib.Pair<i64,Bool>){use(p)==42}`:                                           verify.Failed,
		`fn f(p:re.Fixed){re.via(p)==42 && re.Fixed.size()==0 && re.Fixed.Empty.len()==0}`: verify.Verified,
		`fn f(x:i64){lib.Pair<Bool,String>.choose<i64>(x)==x}`:                             verify.Verified,
		`fn f(x:i64){lib.id(x)+1>x}`:                                                       verify.Failed,
	} {
		t.Run(source, func(t *testing.T) { moduleProof(t, source, want) })
	}
}

func TestVerifyStandardByteOrder(t *testing.T) {
	const source = `let b=import("std:bytes")
fn f(x:u32){
    let le=b.u32LE(x)
    let be=b.u32BE(x)
    let size = (le.len(), be.len()) == (4, 4)
    let decoded = (b.readU32LE(le), b.readU32BE(be))
    let expected = (le.get(3), le.get(2), le.get(1), le.get(0))
    let actual = (be.get(0), be.get(1), be.get(2), be.get(3))
    size && decoded == (some(x), some(x)) && expected == actual
}`
	proveStandard(t, source, "f")
}

func TestVerifyTimeArithmetic(t *testing.T) {
	const source = `let t = import("std:time")
fn valid(n: i64) { n >= -62135596800 && n <= 253402300799 }
fn roundtrip(a: i64, b: i64) {
    let start = t.Instant { unixSeconds: a }
    let end = t.Instant { unixSeconds: b }
    match t.between(start, end) {
        Ok(duration) => valid(a) && valid(b) && t.add(start, duration) == ok(end),
        Err(_) => !valid(a) || !valid(b)
    }
}
fn add(n: i64, seconds: i64) {
    let a = t.Instant { unixSeconds: n }
    let d = t.Duration { seconds: seconds }
    let fits = valid(n) && seconds >= -62135596800 - n && seconds <= 253402300799 - n
    match t.add(a, d) {
        Ok(b) => fits && b.unixSeconds == n + seconds,
        Err(_) => !fits
    }
}`
	proveStandard(t, source, "roundtrip", "add")
}

func proveStandard(t *testing.T, source string, functions ...string) {
	t.Helper()
	s := engine.NewTypeSession()
	checked := s.Analyze("standard.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	for _, name := range functions {
		q, err := verify.BuildWithModules(checked, verify.Options{Function: name, Prove: true}, s.CheckedModules())
		if err != nil {
			t.Fatal(name, err)
		}
		checkQuery(t, q, verify.Verified)
	}
}

func TestVerifyStandardPrimitivesAreUnsupported(t *testing.T) {
	for _, source := range []string{
		`let m=import("std:math");fn f(x:f64){m.sqrt(x).isOk()}`,
		`let b=import("std:bytes");fn f(x:String){b.encodeUTF8(x).isOk()}`,
		`let c=import("std:csv");fn f(x:String){c.decode(x).isOk()}`,
		`let j=import("std:json");fn f(x:String){j.decode(x).isOk()}`,
		`let r=import("std:regex");fn f(x:String){r.isMatch("a",x).isOk()}`,
		`let t=import("std:time");fn f(x:String){t.parseInstant(x).isOk()}`,
		`let fs=import("std:fs");fn f(x:String){fs.readBytes(x).isOk()}`,
		`let h=import("std:host");fn f(x:i64){h.callI64("foo",x).isOk()}`,
	} {
		s := engine.NewTypeSession()
		checked := s.Analyze("entry.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.BuildWithModules(checked, verify.Options{Function: "f"}, s.CheckedModules()); err == nil || !strings.Contains(err.Error(), "verification unsupported") {
			t.Fatal(source, err)
		}
	}
}

func TestVerifyRequiresMatchingSnapshot(t *testing.T) {
	files := proofFiles{"lib.mk": `fn id<T>(x:T)->T{x};{"id":id}`}
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: files})
	checked := s.Analyze("entry.mk", `let lib=import("lib.mk");fn f(x:i64){lib.id(x)==x}`)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	snap := s.CheckedModules()[0]
	for _, modules := range [][]engine.CheckedModuleSnapshot{nil, {snap, snap}, {{Checked: checked, Layout: snap.Layout}}, {{}}} {
		if _, err := verify.BuildWithModules(checked, verify.Options{Function: "f"}, modules); err == nil {
			t.Fatal("accepted invalid source units")
		}
	}
}
func TestImportedDynamicWitness(t *testing.T) {
	moduleProof(t, `fn f(p:lib.Pair<i64,i64>){let r:dyn lib.Read=p;r.get()==42}`, verify.Verified)
}
