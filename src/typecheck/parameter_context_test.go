package typecheck_test

import "testing"

func TestParameterUseContext(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn size(xs){xs.len()};size([1,2])", "i64"},
		{"fn trim(s){s.trim()};trim(\" hi \")", "String"},
		{"fn head(xs){xs.get(0).unwrapOr(0)};head([1,2])", "i64"},
		{"fn head(xs){xs[0]};head([1])", "Union<None,i64>"},
		{"fn inc(xs){xs.map(fn(x){x+1})}; inc([1,2])", "Array<i64>"},
		{"fn apply(f,x){f(x)}; apply(fn(n:i64){n+1},41)", "i64"},
		{"fn apply(f,x){f(x)}; apply(fn(lazy n:i64){n+n},3)", "i64"},
		{"fn apply(g){g(1)};apply(fn(x){x})", "i64"},
		{"fn apply(f,x){f(x)}; apply(fn(n){n+1},41)", "i64"},
		{"struct P{x:i64};fn value(p){p.x};value(P{x:3})", "i64"},
		{"struct Box<T>{value:T};fn get(b){b.value};get(Box{value:42})", "i64"},
		{"fn a(x){x.len()};fn b(x){a(x)};b(\"x\")", "i64"},
		{"fn lenPair(x,y){(x.len(),y)};(lenPair(\"a\",1),lenPair(\"b\",true))", "Tuple<Tuple<i64,i64>,Tuple<i64,Bool>>"},
		{"fn coll(xs){xs.take(2).collect()};coll([1,2,3].iter())", "Array<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestNestedParameterContexts(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn sizes(xs){xs.map(fn(s){s.len()})};sizes([\"a\",\"bc\"])", "Array<i64>"},
		{"fn sorted(xs){xs.sort()};sorted([3,2,1])", "Array<i64>"},
		{"fn dims(x){x.shape()};dims(Tensor.zeros<i64>([2,3,1]))", "Array<i64>"},
		{"let shape=[2,3];fn dims(x){x.shape()};dims(Tensor.zeros<i64>(shape))", "Array<i64>"},
		{"fn unwrap(x){match x{None=>0,v=>v}};let n:i64|None=1;unwrap(n)", "i64"},
		{"fn total(x){x.sum(0)};total([1,2;3,4])", "Array<i64>"},
		{"fn a(x){x.len()};a([1]);a([\"x\"])", "i64"},
		{"fn size(x){x.len()};let first=size([1]);let size=fn(x){x.trim()};size(\"hi\").len()+first", "i64"},
		{"fn key(x){x.get(\"foo\")};key({\"foo\":42})", "Option<i64>"},
		{"fn use(x){x.unwrapOr(0)};use(some(42))", "i64"},
		{"fn use(x){match x{Some(v)=>v,None=>0}};use(some(42))", "i64"},
		{"fn count(xs){let mut n=0;for i in xs{n+=1};n};count(range(3))", "i64"},
		{"fn s(x){x[1:]};s(\"abc\")", "String"},
		{"fn id(x){x};fn run(g){g(1)};run(id)", "i64"},
		{"struct P{x:i64};method P.get(self){self.x};fn get(p){p.get()};get(P{x:3})", "i64"},
		{"type Id i64;method Id.base(self){i64(self)};fn read(x){x.base()};read(Id(1))", "i64"},
		{"enum Value{A(i64),B};fn read(x){match x{Value.A(n)=>n,Value.B=>0}};read(Value.A(1))", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestRejectUnresolvedParameterUses(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"fn size(xs){xs.len()}", "len requires"},
		{"fn size(xs){xs.len()};size(5)", "len requires"},
		{"fn first(xs){xs.get(0)};first([])", "cannot infer"},
		{"fn apply(f){f(1)};apply(fn(x){x});apply(fn(lazy x){x})", "cannot assign"},
		{"fn apply(f){f(1)};apply(fn(x,y){x})", "wrong number"},
		{"struct P{x:i64};fn read(p){p.y};read(P{x:1})", "unknown field y"},
		{"fn size<T>(xs:T){xs.len()};size([1])", "len requires"},
		{"fn id(x){x};fn size(xs){xs.len()};size([1]);size(1)", "cannot assign"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
func TestParameterContextIdentifiesImportedType(t *testing.T) {
	s := associatedModuleSession()
	checkAssociatedType(t, s, `let lib=import("lib.mk");struct P{a:Bool};fn get(p){p.x};get(lib.P{x:3})`, "i64")
	rejectAssociatedType(t, s, `get(P{a:true})`, "cannot assign")
}
