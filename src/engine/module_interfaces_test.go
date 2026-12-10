package engine

import (
	"bytes"
	"strings"
	"testing"
)

func moduleContractFiles() memoryModules {
	return memoryModules{
		"api.mk": `
interface Reader { read(self) -> i64; }
interface Private { secret(self) -> i64; }
fn double(value: impl Reader) { value.read()*2 }
fn compare[T: Reader](a:T,b:T){a.read()==b.read()}
{"Reader":Reader,"double":double,"compare":compare}
`,
		"numbers.mk": `
let api=import("api.mk")
let offset=2
struct Number {value:i64}
impl Number: api.Reader {read(self){self.value+offset}}
method Number.times(self,n:i64){self.value*n}
struct Box[T]{value:T}
impl Box[i64]: api.Reader {read(self){self.value}}
enum Signal{Empty,Value(i64)}
impl Signal: api.Reader {read(self){match self{Signal.Empty=>0,Signal.Value(x)=>x}}}
struct Hidden{value:i64}
method Hidden.secret(self){self.value}
fn hidden(){new Hidden{value:3}}
let initial=api.double(new Number{value:19})
{"Number":Number,"Box":Box,"Signal":Signal,"initial":initial,"hidden":hidden}
`,
		"reexport.mk": `let numbers=import("numbers.mk"); alias N=numbers.Number; {"N":N}`,
		"other.mk": `interface Reader{read(self)->i64}; fn use(v:impl Reader){v.read()}; {"Reader":Reader,"use":use}`,
		"extension.mk": `let numbers=import("numbers.mk"); alias N=numbers.Number; method N.foreign(self){42}; {"N":N}`,
	}
}

func TestPublicModuleInterfacesAndMethods(t *testing.T) {
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:moduleContractFiles()}})
	executeTypedWant(t,s,`let api=import("api.mk"); let nums=import("numbers.mk"); nums.initial`,"42")
	executeTypedWant(t,s,`let n=new nums.Number{value:19}; n.read()+n.times(2)`,"59")
	executeTypedWant(t,s,`api.double(n)`,"42")
	executeTypedWant(t,s,`api.compare[nums.Number](n,n)`,"true")
	typedFailureWant(t,s,`api.double[nums.Number](n)`,"named generic parameters")
	executeTypedWant(t,s,`api.double(new nums.Box[i64]{value:21})`,"42")
	executeTypedWant(t,s,`api.double(nums.Signal.Value(21))`,"42")
	executeTypedWant(t,s,`fn read[T:api.Reader](x:T){x.read()}; read[nums.Number](n)`,"21")
	executeTypedWant(t,s,`struct Local{value:i64}; impl Local: api.Reader {read(self){self.value}}; let local=new Local{value:21}; api.double(local)`,"42")
	executeTypedWant(t,s,`let alias=api; let f:fn(impl alias.Reader)->i64=api.double; f(local)`,"42")
	executeTypedWant(t,s,`let re=import("reexport.mk"); let copy:re.N=n; copy.read()`,"21")
	executeTypedWant(t,s,`interface Own{read(self)->i64}; impl nums.Number: Own {}; fn own(x:impl Own){x.read()}; own(n)`,"21")
	executeTypedWant(t,s,`method nums.Number.extra(self){self.read()+1}; n.extra()`,"22")
	for _,tc:=range []struct{source,want string}{
		{`n.times("wrong")`,"cannot assign"},
		{`method nums.Number.read(self){0}`,"duplicate method"},
		{`impl nums.Number: api.Reader {}`,"duplicate impl"},
		{`let other=import("other.mk"); other.use(n)`,"missing explicit impl"},
		{`fn readPrivate(x:impl api.Private){x.secret()}`,"no exported type Private"},
		{`nums.hidden().secret()`,"unknown field"},
		{`api.double(new nums.Box[u8]{value:1})`,"missing explicit impl"},
		{`let x:api.Reader=n`,"only a generic constraint"},
		{`let mut a=api; fn f(x:impl a.Reader){x.read()}`,"immutable eager module binding"},
	}{
		typedFailureWant(t,s,tc.source,tc.want)
	}
	result:=s.Execute("entry.mk",`import("extension.mk")`)
	if len(result.Diagnostics)==0 || !strings.Contains(result.Diagnostics[0].Message,"receiver must be locally declared") {
		t.Fatalf("foreign extension accepted: %+v",result.Diagnostics)
	}
}

func TestModuleMethodsRequireActivatedImport(t *testing.T) {
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:moduleContractFiles()}})
	executeTypedWant(t,s,`let api=import("api.mk"); fn load(){import("numbers.mk")}; let ns=load(); let n=new ns.Number{value:19}; n.value`,"19")
	typedFailureWant(t,s,`n.read()`,"unknown field")
	typedFailureWant(t,s,`api.double(n)`,"missing explicit impl")
	typedFailureWant(t,s,`method ns.Number.read(self){0}`,"receiver must be locally declared")
	executeTypedWant(t,s,`let numbers=import("numbers.mk"); api.double(n)`,"42")
	// Shadowing a successfully initialized import does not undo its
	// already executed nominal declarations.
	executeTypedWant(t,s,`let numbers=0; n.read()`,"21")
	executeTypedWant(t,s,`api.double(n)`,"42")
}

func TestModuleMethodInitializationRollback(t *testing.T) {
	var out bytes.Buffer
	files:=moduleContractFiles()
	files["bad.mk"]=`
let nums=import("numbers.mk")
struct Bad{value:i64}
method Bad.read(self){self.value}
print(nums.initial)
1/0
{"Bad":Bad}
`
	s:=NewSession(Options{Typed:true,Stdout:&out,Modules:ModuleOptions{Source:files}})
	for range 2 {
		res:=s.Execute("entry.mk",`let bad=import("bad.mk")`)
		if len(res.Diagnostics)==0 || !strings.Contains(res.Diagnostics[0].Message,"division by zero") {
			t.Fatalf("failed module retry leaked registry entries: %+v",res.Diagnostics)
		}
	}
	if out.String()!="42\n42\n" {t.Fatal(out.String())}
	// Nested dependencies remain initialized and usable after parent failure.
	executeTypedWant(t,s,`let nums=import("numbers.mk"); let api=import("api.mk"); api.double(new nums.Number{value:19})`,"42")
}

func TestModuleContractRegistryIsSessionLocal(t *testing.T) {
	files:=moduleContractFiles()
	for range 2 {
		s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
		executeTypedWant(t,s,`let api=import("api.mk"); let nums=import("numbers.mk"); api.double(new nums.Number{value:19})`,"42")
	}
}
