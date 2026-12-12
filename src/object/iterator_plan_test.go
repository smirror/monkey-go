package object

import "testing"

func TestIteratorPlanIndependentCursors(t *testing.T){
	n:=0
	plan:=NewIteratorPlan(&Range{Start:0,Stop:3,Step:1}).Transform(func(v Object)(Object,bool){
		n++;return v,true
	}).Take(1)
	a,b:=plan.Iterator(),plan.Iterator()
	for _,cursor:=range []Iterator{a,b}{
		v,more:=cursor.Next()
		if !more||v.(*Integer).Value!=0{t.Fatal("wrong cursor start")}
		if _,more:=cursor.Next();more{t.Fatal("take did not short circuit")}
	}
	if n!=2{t.Fatal("callback evaluation count",n)}
}
