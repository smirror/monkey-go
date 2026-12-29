package conformance

import "testing"

func TestNamedMemberArguments(t *testing.T) {
	const id = `struct Id {}; method Id.it<T>(self,x:T)->T{x};let v=Id{};`
	for source, want := range map[string]string{
		id + `v.it<Array<i64>>([42])`:   "[42]",
		id + `v.it<Matrix<i64>>([42;])`: "[42;]",
		id + `v.it<HashMap<String,Tuple<Option<i64>, Bool>>>({"x":(some(42),true)})`: "{x: (Some(42), true)}",
		id + `v.it<Option<i64>>(none())`:                                             "None",
		`struct Box{};impl Box{ id<T>(v:T)->T{v} }; Box.id<Matrix<i64>>([42;])`:      "[42;]",
		`struct Box{fs:Tuple<fn()->i64>};let b=Box{fs:(fn(){42},)};b.fs[0]()`:        "42",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, source, want) })
	}
}

func TestRemovedExplicitTypeArguments(t *testing.T) {
	const decl = `struct Id {}; method Id.it<T>(self,x:T)->T{x};let v=Id{};fn id<T>(x:T)->T{x};print(0);`
	for _, call := range []string{
		`id<[i64]>([1])`, `v.it<[i64;]>([1;])`, `id<{String:i64}>({"x":1})`,
		`v.it<(i64,Bool)>((1,true))`, `id<i64?>(some(1))`, `v.it<()>(())`,
		`Tensor.narrow<[i64]>([1])`, `id<Array<i64?>>([some(1)])`,
	} {
		got := compareChecked(t, decl+call)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("expected rejection before execution: %s", call)
		}
	}
}

func TestRepeatedReceiverDispatch(t *testing.T) {
	const pair = `struct Pair<A,B>{a:A,b:B};`
	const methods = `method<T> Pair<T,T>.pick(self)->T{self.b};method<T> Pair<Array<T>,T>.pick(self)->T{self.a.get(0).unwrapOr(self.b)};`
	const read = `interface R{read(self)->i64};impl<T> Pair<T,T>:R{read(self){42}};impl Pair<i64,Bool>:R{read(self){23}};fn get<T:R>(x:T)->i64{x.read()};`
	for source, want := range map[string]string{
		methods + `(Pair{a:true,b:false}.pick(),Pair{a:[42],b:2}.pick())`:                       "(false, 42)",
		read + `(get(Pair{a:1,b:2}),get(Pair{a:1,b:true}))`:                                     "(42, 23)",
		read + `let a:dyn R=Pair{a:"a",b:"b"};let b:dyn R=Pair{a:1,b:true};(a.read(),b.read())`: "(42, 23)",
		methods + `fn choose<T>(x:Pair<T,T>)->T{x.pick()};choose(Pair{a:"a",b:"b"})`:            "b",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, pair+source, want) })
	}
}
