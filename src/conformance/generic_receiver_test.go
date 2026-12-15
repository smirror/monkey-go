package conformance

import "testing"

func TestRepeatedReceiverDispatch(t *testing.T) {
	const pair = `struct Pair[A,B]{a:A,b:B};`
	const methods = `method[T] Pair[T,T].pick(self)->T{self.b};method[T] Pair[Array[T],T].pick(self)->T{self.a.get(0).unwrapOr(self.b)};`
	const read = `interface R{read(self)->i64};impl[T] Pair[T,T]:R{read(self){42}};impl Pair[i64,Bool]:R{read(self){23}};fn get[T:R](x:T)->i64{x.read()};`
	for source, want := range map[string]string{
		methods + `(Pair{a:true,b:false}.pick(),Pair{a:[42],b:2}.pick())`:                       "(false, 42)",
		read + `(get(Pair{a:1,b:2}),get(Pair{a:1,b:true}))`:                                     "(42, 23)",
		read + `let a:dyn R=Pair{a:"a",b:"b"};let b:dyn R=Pair{a:1,b:true};(a.read(),b.read())`: "(42, 23)",
		methods + `fn choose[T](x:Pair[T,T])->T{x.pick()};choose(Pair{a:"a",b:"b"})`:            "b",
	} {
		t.Run(source, func(t *testing.T) { checkValue(t, pair+source, want) })
	}
}
