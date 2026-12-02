package object

import (
	"monkey-go/src/types"
	"testing"
)

func testRecord(t *testing.T,layout *types.Type,value Object)*Record{
	t.Helper()
	record,ok:=NewRecord(layout,[]Object{value})
	if !ok{t.Fatal("record construction failed")}
	return record
}

func TestRecordLayoutAndEquality(t *testing.T){
	layout,_:=types.NewStruct("Point",[]types.Field{{Name:"x",Type:types.I64}})
	other,_:=types.NewStruct("Other",[]types.Field{{Name:"x",Type:types.I64}})
	values:=[]Object{&Integer{Value:42}}
	a,ok:=NewRecord(layout,values)
	if !ok{t.Fatal("invalid record")}
	values[0]=&Integer{Value:0}
	if a.Type()!=RECORD_OBJ || a.Inspect()!="Point {x: 42}"{t.Fatal(a.Inspect())}
	if v,ok:=a.Get("x");!ok || v.Inspect()!="42"{t.Fatal("stored field changed")}
	if _,ok:=a.Get("y");ok{t.Fatal("invented field")}
	for _,tc:=range []struct{value Object;equal bool}{
		{testRecord(t,layout,&Integer{Value:42}),true},
		{testRecord(t,layout,&Integer{Value:1}),false},
		{testRecord(t,other,&Integer{Value:42}),false},
		{&Array{Elements:values},false},
	}{
		got,err:=EqualValues(a,tc.value)
		if err!=nil || got!=tc.equal{t.Fatal(got,err)}
	}
}

func TestRecordRejectsInvalidHostLayout(t *testing.T){
	layout,_:=types.NewStruct("Point",[]types.Field{{Name:"x",Type:types.I64}})
	for _,tc:=range []struct{layout *types.Type;values []Object}{
		{nil,nil},{types.I64,nil},{layout,nil},{layout,[]Object{nil}},
		{layout,[]Object{&Null{}}},
	}{
		if _,ok:=NewRecord(tc.layout,tc.values);ok{t.Fatal("invalid host record accepted")}
	}
}
