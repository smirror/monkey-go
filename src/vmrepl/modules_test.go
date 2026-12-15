package vmrepl

import(
	"bytes"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/vm"
	"testing"
)

type moduleFixtures struct{
	files map[string]string
	reads map[string]int
}

func(f *moduleFixtures) ReadText(path string)(string,fileio.Failure){
	f.reads[path]++
	if source,ok:=f.files[path];ok{return source,""}
	return "",fileio.NotFound
}

func newModuleFixture(files map[string]string,out *bytes.Buffer)(*Session,*moduleFixtures){
	f:=&moduleFixtures{files:files,reads:make(map[string]int)}
	return NewSessionWithModules(vm.Options{Stdout:out},engine.ModuleOptions{Source:f}),f
}

func TestVMImportedParser(t *testing.T) {
	s, _ := newModuleFixture(map[string]string{
		"ids.mk": `type Id=u8;{"Id":Id}`,
	}, &bytes.Buffer{})
	want(t,s,`let ids=import("ids.mk");let parse=ids.Id.parse;ids.Id.parse("42")`,"Ok(Id(42))")
	want(t,s,`(parse("0xFF"),parse("256"),parse("255"))`,"(Err(invalid_syntax), Err(overflow), Ok(Id(255)))")
}

func TestVMImportedDefinedCollection(t *testing.T) {
	var out bytes.Buffer
	s, files := newModuleFixture(map[string]string{
		"lib.mk": `alias Raw=Array[u8]; type Bytes=Raw; const first=Bytes([1,2]); {"Raw":Raw,"Bytes":Bytes,"first":first}`,
	}, &out)
	want(t, s, `let lib=import("lib.mk");let a=lib.Bytes([1,2]);a==lib.first`, "true")
	want(t, s, `let mut copy=lib.Raw(a);copy[0]=255;(copy,lib.Raw(a))`, "([255, 2], [1, 2])")
	want(t, s, `let other=import("lib.mk");other.Bytes(copy)==a`, "false")
	if files.reads["lib.mk"] != 1 { t.Fatal(files.reads) }
}

func TestVMCheckedModuleValueAndClosure(t *testing.T){
	var out bytes.Buffer
	s,f:=newModuleFixture(map[string]string{
		"lib.mk":`let mut n=40;print("init");fn next(x:i64)->i64{n+=x;n};{"next":next,"base":n}`,
	},&out)
	want(t,s,`let lib=import("lib.mk");lib.base`,"40")
	want(t,s,`lib.next(1)`,"41")
	want(t,s,`let other=import("lib.mk");other.next(1)`,"42")
	if out.String()!="init\n" || f.reads["lib.mk"]!=1{t.Fatal(out.String(),f.reads)}
}

func TestVMModuleLazyInitializationAndDependencies(t *testing.T){
	var out bytes.Buffer
	s,_:=newModuleFixture(map[string]string{
		"base.mk":`print("base");{"x":40}`,
		"outer.mk":`let base=import("base.mk");print("outer");{"x":base.x+2}`,
	},&out)
	want(t,s,`fn load()->i64{import("outer.mk").x};()`,"()")
	if out.Len()!=0{t.Fatal("module initialized during checking or function definition")}
	want(t,s,`load()`,"42")
	want(t,s,`load()`,"42")
	if out.String()!="base\nouter\n"{t.Fatal(out.String())}
}

func TestVMModuleImportedMethods(t *testing.T){
	var out bytes.Buffer
	s,_:=newModuleFixture(map[string]string{
		"lib.mk":`interface Reader{read(self)->i64};struct P{x:i64};impl P:Reader{read(self){self.x}};{"P":P,"Reader":Reader}`,
	},&out)
	want(t,s,`let lib=import("lib.mk");let p=lib.P{x:42};p.read()`,"42")
	want(t,s,`let r:dyn lib.Reader=p;r.read()`,"42")
	want(t,s,`fn get[T:lib.Reader](x:T)->i64{x.read()};get(p)`,"42")
}

func TestVMModuleGenericAndAssociatedMembers(t *testing.T){
	var out bytes.Buffer
	s,_:=newModuleFixture(map[string]string{
		"lib.mk":`struct Box[T]{value:T};impl Box{const BASE=40;of(x:T)->Box[T]{Box[T]{value:x}};get(self)->T{self.value}};fn id[T](x:T)->T{x};{"Box":Box,"id":id}`,
	},&out)
	want(t,s,`let lib=import("lib.mk");const n=lib.Box[i64].BASE+2;n`,"42")
	want(t,s,`lib.Box[i64].BASE`,"40")
	want(t,s,`lib.Box[i64].of(42).get()`,"42")
	want(t,s,`lib.id(42)`,"42")
	want(t,s,`lib.id[Bool](true)`,"true")
}

func TestVMModuleFailureDoesNotPublishNamespace(t *testing.T){
	var out bytes.Buffer
	s,f:=newModuleFixture(map[string]string{
		"bad.mk":`print("attempt");1/0;{"n":42}`,
	},&out)
	fail(t,s,`let bad=import("bad.mk");bad.n`,"division by zero")
	fail(t,s,`bad.n`,"identifier not found")
	fail(t,s,`import("bad.mk")`,"division by zero")
	if out.String()!="attempt\nattempt\n" || f.reads["bad.mk"]!=1{t.Fatal(out.String(),f.reads)}
}

func TestVMModuleRejectsBeforeEffects(t *testing.T){
	var out bytes.Buffer
	s,_:=newModuleFixture(map[string]string{
		"bad.mk":`print("must not run");{"x":[1,2][:1]}`,
		"cycle.mk":`let self=import("cycle.mk");{"self":self}`,
	},&out)
	fail(t,s,`print("entry");import("bad.mk")`,"unsupported")
	fail(t,s,`import("cycle.mk")`,"cyclic")
	if out.Len()!=0{t.Fatal(out.String())}
}
