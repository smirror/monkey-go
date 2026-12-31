package typecheck_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestNaturalArgumentKindsAndInference(t *testing.T) {
	const decl = `struct Vec<T,const N>{data:Array<T> shape(N)}; fn same<T,const N>(a:Vec<T,N>,b:Vec<T,N>){b};`
	checkType(t, decl+`same`, `fn<T,const N>(Vec<T,N>,Vec<T,N>)->Vec<T,N>`)
	checkType(t, decl+`let x:Vec<i64,2>=Vec{data:[1,2]}; same(x,Vec<i64,0x2>{data:[3,4]})`, `Vec<i64,2>`)
	for source, want := range map[string]string{
		`same(Vec<i64,2>{data:[1,2]},Vec<i64,3>{data:[1,2,3]})`: "cannot assign",
		`Vec<2,2>{data:[]}`:                          "natural literal 2 is not a type",
		`Vec<i64,9223372036854775808>{data:[]}`:      "expected a nonnegative",
		`fn f<const N>(v:Vec<N,1>){v}`:               "natural parameter N is not a type",
		`fn f<T>(v:Vec<T,T>){v}`:                     "expected a nonnegative",
		`fn f<T>(v:T<i64>){v}`:                       "takes no type arguments",
		`fn f<const N>(v:Vec<i64,N<i64>>){v}`:        "expected a nonnegative",
		`struct Bad{x:Array<i64> shape(1)}`:          "shape requires a struct with natural parameters",
		`struct Bad<const N>{x:Array<i64> shape(M)}`: "expected a nonnegative",
	} {
		t.Run(source, func(t *testing.T) { reject(t, decl+source, want) })
	}
}

func TestNaturalMemberBindersAcrossSubmissions(t *testing.T) {
	s := engine.NewTypeSession()
	checkAssociatedType(t, s, `struct Tag<const N>{}; struct P{}; ()`, "Unit")
	checkAssociatedType(t, s, `impl Tag { const EMPTY:Array<Tag<N>>=[]; copy(self)->Tag<N>{self} make()->Tag<N>{Tag<N>{}} }; Tag<3>.make().copy()`, "Tag<3>")
	checkAssociatedType(t, s, `Tag<2>.EMPTY`, "Array<Tag<2>>")
	checkAssociatedType(t, s, `method P.id<const N>(self,x:Tag<N>)->Tag<N>{x}; let f=P{}.id; f<2>(Tag<2>{})`, "Tag<2>")
	rejectAssociatedType(t, s, `f<2>(Tag<3>{})`, "cannot assign")
}

func TestImportedNaturalParameters(t *testing.T) {
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: associatedModuleSources{
		"lib.mk": `struct V<const N>{data:Array<i64> shape(N)}; {"V":V}`,
	}})
	checkAssociatedType(t, s, `import "lib.mk" as lib; let x:lib.V<0>=lib.V{data:[]}; x`, "V<0>")
	rejectAssociatedType(t, s, `let y:lib.V<1>=x`, "cannot assign")
}

func TestNaturalImplicitInterfaceReceiver(t *testing.T) {
	checkType(t, `interface Count{count(self)->i64}
struct Row<const N>{data:Array<i64> shape(N)}
impl Row:Count {count(self){self.data.len()}}
fn count<T:Count>(row:T){row.count()}
let row:(Row<2>)=Row{data:[1,2]}; count(row)`, "i64")
}
