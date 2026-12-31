package typecheck_test

import "testing"

const conditionalReader = `interface Reader{read(self)->i64};
struct Number{value:i64}; impl Number:Reader{read(self){self.value}};
struct Box<T>{value:T};
impl<T:Reader> Box<T>:Reader{read(self){self.value.read()}};
fn read<R:Reader>(x:R)->i64{x.read()};`

func TestConditionalReceiverTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{conditionalReader + `read(Box{value:Number{value:42}})`, "i64"},
		{conditionalReader + `read(Box{value:Box{value:Number{value:42}}})`, "i64"},
		{conditionalReader + `fn relay<T:Reader>(x:T)->i64{read(Box{value:x})}; relay(Number{value:42})`, "i64"},
		{conditionalReader + `fn relay<T:Reader>(x:Box<T>)->i64{x.read()}; relay(Box{value:Number{value:42}})`, "i64"},
		{`interface Reader{read(self)->i64}; struct Box<T>{value:T}; method<T:Reader> Box<T>.read(self)->i64{self.value.read()}; impl<T:Reader> Box<T>:Reader{}; struct P{x:i64}; impl P:Reader{read(self){self.x}}; Box{value:P{x:42}}.read()`, "i64"},
		{`interface Reader{read(self)->i64}; struct P{x:i64}; impl P:Reader{read(self){self.x}}; struct Box<T>{value:T}; method<T:Reader> Box<T>.read(self)->i64{self.value.read()}; impl Box<P>:Reader{}; fn read<R:Reader>(x:R){x.read()}; read(Box{value:P{x:42}})`, "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestConditionalReceiverRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{conditionalReader + `read(Box{value:true})`, "does not satisfy interface Reader"},
		{conditionalReader + `Box{value:true}.read()`, "does not satisfy interface Reader"},
		{conditionalReader + `read(Box{value:Box{value:true}})`, "does not satisfy interface Reader"},
		{conditionalReader + `fn bad<T>(x:T){read(Box{value:x})}`, "cannot infer a type satisfying interface Reader"},
		{conditionalReader + `fn bad<T>(x:Box<T>){x.read()}`, "cannot infer a type satisfying interface Reader"},
		{conditionalReader + `struct Other{value:i64}; read(Box{value:Other{value:1}}); impl Other:Reader{read(self){self.value}}`, "missing explicit impl"},
		{conditionalReader + `impl Box<Bool>:Reader{}`, "duplicate impl"},
		{`interface Reader{read(self)->i64}; struct Box<T>{value:T}; method<T:Reader> Box<T>.read(self)->i64{self.value.read()}; impl<T> Box<T>:Reader{}`, "cannot infer a type satisfying interface Reader"},
		{`interface Reader{read(self)->i64}; struct Box<T>{value:T}; method<T:Reader> Box<T>.read(self)->i64{self.value.read()}; impl Box<Bool>:Reader{}`, "does not satisfy interface Reader"},
		{`interface Reader{read(self)->i64}; struct Box<T>{value:T}; method<T:Reader> Box<T>.read(self)->i64{self.value.read()}; fn read<R:Reader>(x:R){x.read()}; struct P{x:i64}; impl P:Reader{read(self){self.x}}; read(Box{value:P{x:42}})`, "missing explicit impl"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
