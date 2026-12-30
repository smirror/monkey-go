package vmrepl

import (
	"bytes"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/vm"
	"testing"
)

type moduleFixtures struct {
	files map[string]string
	reads map[string]int
}

func (f *moduleFixtures) ReadText(path string) (string, fileio.Failure) {
	f.reads[path]++
	if source, ok := f.files[path]; ok {
		return source, ""
	}
	return "", fileio.NotFound
}

func newModuleFixture(files map[string]string, out *bytes.Buffer) (*Session, *moduleFixtures) {
	f := &moduleFixtures{files: files, reads: make(map[string]int)}
	return NewSessionWithModules(vm.Options{Stdout: out}, engine.ModuleOptions{Source: f}), f
}

func TestVMImportedParser(t *testing.T) {
	s, _ := newModuleFixture(map[string]string{
		"ids.mk": `type Id u8;{"Id":Id}`,
	}, &bytes.Buffer{})
	want(t, s, `import ids as ids;let parse=ids.Id.parse;ids.Id.parse("42")`, "Ok(Id(42))")
	want(t, s, `(parse("0xFF"),parse("256"),parse("255"))`, "(Err(invalid_syntax), Err(overflow), Ok(Id(255)))")
}

func TestVMImportedDefinedCollection(t *testing.T) {
	var out bytes.Buffer
	s, files := newModuleFixture(map[string]string{
		"lib.mk": `type Bytes Array<u8>; const first=Bytes([1,2]); {"Bytes":Bytes,"first":first}`,
	}, &out)
	want(t, s, `import lib as lib;let a=lib.Bytes([1,2]);a==lib.first`, "true")
	want(t, s, `let mut copy=underlying(a);copy[0]=255;(copy,underlying(a))`, "([255, 2], [1, 2])")
	want(t, s, `import lib as other;other.Bytes(copy)==a`, "false")
	if files.reads["lib.mk"] != 1 {
		t.Fatal(files.reads)
	}
}

func TestVMCheckedModuleValueAndClosure(t *testing.T) {
	var out bytes.Buffer
	s, f := newModuleFixture(map[string]string{
		"lib.mk": `let mut n=40;print("init");fn next(x:i64)->i64{n+=x;n};{"next":next,"base":n}`,
	}, &out)
	want(t, s, `import lib as lib;lib.base`, "40")
	want(t, s, `lib.next(1)`, "41")
	want(t, s, `import lib as other;other.next(1)`, "42")
	if out.String() != "init\n" || f.reads["lib.mk"] != 1 {
		t.Fatal(out.String(), f.reads)
	}
}

func TestVMModuleLazyInitializationAndDependencies(t *testing.T) {
	var out bytes.Buffer
	s, _ := newModuleFixture(map[string]string{
		"base.mk":  `print("base");{"x":40}`,
		"outer.mk": `import base as base;print("outer");{"x":base.x+2}`,
	}, &out)
	want(t, s, `fn load()->i64{import outer as m;m.x};()`, "()")
	if out.Len() != 0 {
		t.Fatal("module initialized during checking or function definition")
	}
	want(t, s, `load()`, "42")
	want(t, s, `load()`, "42")
	if out.String() != "base\nouter\n" {
		t.Fatal(out.String())
	}
}

func TestVMModuleImportedMethods(t *testing.T) {
	var out bytes.Buffer
	s, _ := newModuleFixture(map[string]string{
		"lib.mk": `interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};{"P":P,"Reader":Reader}`,
	}, &out)
	want(t, s, `import lib as lib;let p=lib.P{x:42};p.read()`, "42")
	want(t, s, `let r:dyn lib.Reader=p;r.read()`, "42")
	want(t, s, `fn get<T:lib.Reader>(x:T)->i64{x.read()};get(p)`, "42")
}

func TestVMModuleGenericAndAssociatedMembers(t *testing.T) {
	var out bytes.Buffer
	s, _ := newModuleFixture(map[string]string{
		"lib.mk": `struct Box<T>{value:T};impl Box{const BASE=40;of(x:T)->Box<T>{Box<T>{value:x}};get(self)->T{self.value}};fn id<T>(x:T)->T{x};{"Box":Box,"id":id}`,
	}, &out)
	want(t, s, `import lib as lib;const n=lib.Box<i64>.BASE+2;n`, "42")
	want(t, s, `lib.Box<i64>.BASE`, "40")
	want(t, s, `lib.Box<i64>.of(42).get()`, "42")
	want(t, s, `lib.id(42)`, "42")
	want(t, s, `lib.id<Bool>(true)`, "true")
}

func TestVMModuleFailureDoesNotPublishNamespace(t *testing.T) {
	var out bytes.Buffer
	s, f := newModuleFixture(map[string]string{
		"bad.mk": `print("attempt");1/0;{"n":42}`,
	}, &out)
	fail(t, s, `import bad as bad;bad.n`, "division by zero")
	fail(t, s, `bad.n`, "identifier not found")
	fail(t, s, `import bad as bad;`, "division by zero")
	if out.String() != "attempt\nattempt\n" || f.reads["bad.mk"] != 1 {
		t.Fatal(out.String(), f.reads)
	}
}

func TestVMModuleRejectsBeforeEffects(t *testing.T) {
	var out bytes.Buffer
	s, _ := newModuleFixture(map[string]string{
		"bad.mk":   `print("must not run");{"x":` + oversizedMatrix() + `}`,
		"cycle.mk": `import cycle as self;{"self":self}`,
	}, &out)
	fail(t, s, `print("entry");import bad as bad;`, "oversized matrix")
	fail(t, s, `import cycle as cycle;`, "cyclic")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
}
func TestVMModuleOwnerArguments(t *testing.T) {
	s, _ := newModuleFixture(map[string]string{
		"box.mk": `struct Box<T>{value:T};impl Box{const EMPTY:Array<T>=[]; count()->i64{Box<T>.EMPTY.len()} id<U>(x:U)->U{x} };{"Box":Box}`,
		"re.mk":  `import box as lib;const empty=lib.Box<Array<Bool>>.EMPTY;{"empty":empty}`,
	}, &bytes.Buffer{})
	want(t, s, `import box as b;const empty=b.Box<u8>.EMPTY;empty`, "[]")
	want(t, s, `import re as re;import box as lib;let xs:Array<Array<Bool>>=re.empty;(xs,lib.Box<i64>.EMPTY,lib.Box<i64>.count())`, "([], [], 0)")
	want(t, s, `let count=b.Box<Bool>.count;(count(),b.Box<i64>.id("a"),b.Box<String>.id<Bool>(true))`, "(0, a, true)")
}
func TestVMPolymorphicModuleValues(t *testing.T) {
	s, _ := newModuleFixture(map[string]string{
		"lib.mk": `fn make(x:i64)->fn<T>(T)->i64{fn<U>(y:U)->i64{x}};let get=make(42);{"make":make,"get":get}`,
	}, &bytes.Buffer{})
	want(t, s, `fn use(f:fn<T>(T)->i64)->i64{f(true)};()`, "()")
	want(t, s, `import lib as lib;let f=lib.make(23);(use(f),use(lib.get),lib.get("x"))`, "(23, 42, 42)")
	want(t, s, `let g=lib.get;(g<i64>(1),f(2),g==f)`, "(42, 23, false)")
	want(t, s, `fn newer<T>(x:T)->i64{77};(use(newer),use(f))`, "(77, 23)")
}
func TestRepeatedReceiverModules(t *testing.T) {
	s, _ := newModuleFixture(map[string]string{
		"p.mk": `interface R{read(self)->i64};struct Pair<A,B>{a:A,b:B};impl<T> Pair<T,T>:R{read(self){42}};impl Pair<i64,Bool>:R{read(self){23}};method<T> Pair<T,T>.pick(self)->T{self.a};{"R":R,"Pair":Pair}`,
	}, &bytes.Buffer{})
	want(t, s, `import p as lib;fn get<T:lib.R>(x:T)->i64{x.read()};let p=lib.Pair{a:1,b:2};(get(p),p.pick())`, "(42, 1)")
	want(t, s, `let q=lib.Pair{a:1,b:true};let r:dyn lib.R=q;(get(q),r.read())`, "(23, 23)")
}
