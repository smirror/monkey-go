package typecheck_test

import "testing"

const affineAPI = `
struct Open {}
struct Closed {}
affine struct Handle<S> { id: i64 }
fn open() -> Handle<Open> { Handle { id: 42 } }
fn send(h: Handle<Open>) -> Handle<Open> { h }
fn close(h: Handle<Open>) -> Handle<Closed> { Handle<Closed> { id: h.id } }
`

func TestAffineOwnership(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let h = open(); let next = send(h); close(next).id`, "i64"},
		{`fn forward<S>(x: Handle<S>) -> Handle<S> { x }; close(forward<Open>(forward(open())))`, "Handle<Closed>"},
		{`let h = open(); let alias = h; close(alias)`, "Handle<Closed>"},
		{`let h = open(); let h = send(h); close(h)`, "Handle<Closed>"},
		{`fn unused(h: Handle<Open>) { () }; unused(open())`, "Unit"},
		{`let unused = open(); ()`, "Unit"},
		{`fn maybe(h: Handle<Open>, b: Bool) { if b { close(h) }; () }; maybe(open(), false)`, "Unit"},
		{`fn choose(h: Handle<Open>, b: Bool) { if b { return close(h) }; close(h) }; choose(open(), true)`, "Handle<Closed>"},
		{`fn choose(h: Handle<Open>, b: Bool) { match b { true => close(h), false => close(h) } }; choose(open(), true)`, "Handle<Closed>"},
		{`for i in range(2) { let h = open(); close(h) }`, "Unit"},
		{`struct Box<T>{x:T}; let a = Box{x:42}; let b=a; [a.x,b.x,a.x]`, "Array<i64>"},
		{`const n = 42; let h = open(); fn(x:Handle<Open>){x.id+n}(h)`, "i64"},
		{`let h = open(); if false { close(h) } else { close(h) }`, "Handle<Closed>"},
		{`let h = open(); (-h.id, [1,2][0:1], [1,2;], {"id":42})`, "Tuple<i64,Array<i64>,Matrix<i64>,HashMap<String,i64>>"},
		{`let affine = 21; affine + affine`, "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, affineAPI+tc.source, tc.want) })
	}
	checkType(t, `struct Handle<T>{id:T}; let h = Handle{id:42}; (h,h)`, "Tuple<Handle<i64>,Handle<i64>>")
}

func TestAffineRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`let h = open(); close(h); send(h)`, "already moved"},
		{`let h = open(); close(h); close(h)`, "already moved"},
		{`let h = open(); let alias = h; close(alias); send(h)`, "already moved"},
		{`let h = open(); let copy = h; h.id`, "already moved"},
		{`let h = open(); h.id + h.id`, "already moved"},
		{`send(close(open()))`, "cannot assign Handle<Closed> to Handle<Open>"},
		{`let b = false; let h = open(); if b { close(h) }; send(h)`, "already moved"},
		{`let b = false; let h = open(); match b { true => {close(h); ()}, false => () }; close(h)`, "already moved"},
		{`let b = false; let h = open(); b && (close(h).id > 0); close(h)`, "already moved"},
		{`let h = open(); while h.id > 0 { break }`, "loop or guard"},
		{`let h = open(); for i in range(2) { close(h) }`, "loop or guard"},
		{`let h = open(); fn capture() { close(h) }`, "captured"},
		{`fn capture(h:Handle<Open>){fn(){h.id}}`, "captured"},
		{`fn twice(lazy x:i64){x+x}; let h=open(); twice(h.id)`, "captured"},
		{`fn twice(lazy h:Handle<Open>){h.id}`, "cannot be lazy"},
		{`let mut h = open(); close(h)`, "immutable"},
		{`fn use(mut h:Handle<Open>){h.id}`, "immutable"},
		{`let h = open(); [h]`, "cannot store"},
		{`let h = open(); {"h":h}`, "cannot store"},
		{`let h = open(); (h, 1)`, "cannot store"},
		{`some(open())`, "cannot store"},
		{`struct Ref<T>{value:T}; Ref{value:open()}`, "cannot store"},
		{`struct Hidden{value:Handle<Open>}`, "cannot store"},
		{`struct Hidden{run:fn(Handle<Open>)->i64}`, "cannot store"},
		{`Handle<Handle<Open>>{id:42}`, "cannot nest"},
		{`let h=open(); {h.id:h.id}`, "already moved"},
		{`let h=open(); [h.id,h.id;]`, "already moved"},
		{`let h=open(); (h.id,-h.id)`, "already moved"},
		{`enum Hidden{Value(Handle<Open>)}`, "cannot store"},
		{`type Hidden Handle<Open>`, "cannot store"},
		{`let h = open(); ref(h)`, "identifier not found: ref"},
		{`fn duplicate<T>(x:T){(x,x)}; duplicate(open())`, "cannot store"},
		{`fn ignore<T>(x:T){()}; ignore(open())`, "unsupported escape"},
		{`fn ignore(x){()}; ignore(open())`, "unsupported escape"},
		{`fn ignore<T>(x:T){()}; ignore<Handle<Open>>(open())`, "cannot store"},
		{`fn id<T>(x:T){x}; let f:fn(Handle<Open>)->Handle<Open> = id; f(open())`, "direct calls"},
		{`let h = open(); match h { x => x.id }`, "unsupported escape"},
		{`let h = open(); let Handle<Open>{id} = h`, "unsupported escape"},
		{`let twice=macro(x){x+x}; let h=open(); twice(h.id)`, "already moved"},
		{`method Handle<Open>.get(self){self.id}; let h=open(); let f=h.get; f()`, "unsupported escape"},
		{`interface Read{read(self)->i64}; impl Handle<Open>:Read{read(self){self.id}}; let d:dyn Read=open()`, "erase ownership"},
		{`let h = open(); print(h)`, "unsupported escape"},
		{`let a = if true {let h=open()} else {open()}; a.id + h.id`, "trailing let"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, affineAPI+tc.source, tc.want) })
	}
}
