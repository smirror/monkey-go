package typecheck_test

import "testing"

func TestDefinedCompositeTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`alias Raw=Array[u8];type Scores=Raw;Scores([1,2])`,"Scores"},
		{`alias Raw=Array[i64];type Scores=Raw;Raw(Scores([]))`,"Array[i64]"},
		{`type Pair=Tuple[u8,String];Pair((42,"x"))`,"Pair"},
		{`type Grid=Matrix[u8];Grid([1,2;3,4])`,"Grid"},
		{`type Dict=HashMap[String,u8];Dict({"x":42})`,"Dict"},
		{`alias Raw=fn(i64)->i64;type Job=Raw;let f=Job(fn(x){x+1});Raw(f)(41)`,"i64"},
		{`alias Raw=Option[i64];type Maybe=Raw;Raw(Maybe(none()))`,"Option[i64]"},
		{`alias Raw=Result[i64,String];type Outcome=Raw;Outcome(ok(42))`,"Outcome"},
		{`alias Raw=i64|String;type Value=Raw;Raw(Value("a"))`,"Union[String,i64]"},
		{`struct Point{x:i64};type P=Point;Point(P(new Point{x:42})).x`,"i64"},
		{`type Scores=Array[i64];const s=Scores([1,2]);s`,"Scores"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestDefinedCompositeTypeErrors(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{`alias Raw=Array[i64];type Scores=Raw;let s:Scores=[1]`,"cannot assign"},
		{`alias Raw=Array[i64];type Scores=Raw;let xs:Array[u8]=[1];Scores(xs)`,"cannot convert"},
		{`type A=Array[i64];type B=Array[i64];A(B([1]))`,"cannot convert"},
		{`alias Raw=Array[i64];Raw([1])`,"not a scalar conversion target"},
		{`type Scores=Array[i64];let s=Scores([1]);s[0]`,"cannot index"},
		{`type Scores=Array[i64];{Scores([1]):42}`,"hashable"},
		{`type Value=i64|String;{Value(1):42}`,"hashable"},
		{`type Job=fn(i64)->i64;Job(fn(x){x+1})(41)`,"cannot call"},
		{`type Job=fn(i64)->i64;const f=Job(fn(x){x})`,"not allowed in a constant expression"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
