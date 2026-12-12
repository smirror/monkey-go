package object

import(
	"monkey-go/src/types"
	"testing"
)

func TestDynamicValueNominalEquality(t *testing.T){
	signature,_:=types.Callable(nil,types.I64)
	first,_:=types.NewInterface("Reader",[]types.Requirement{{Name:"read",Signature:signature}})
	second,_:=types.NewInterface("Reader",[]types.Requirement{{Name:"read",Signature:signature}})
	layout,_:=types.NewStruct("Number",[]types.Field{{Name:"value",Type:types.I64}})
	record,_:=NewRecord(layout,[]Object{&Integer{42}})
	a,_:=NewDynamicValue(first,record)
	b,_:=NewDynamicValue(first,record)
	other,_:=NewDynamicValue(second,record)
	if equal,err:=EqualValues(a,b);!equal||err!=nil{t.Fatal("equal nominal packages differ")}
	if equal,err:=EqualValues(a,other);equal||err!=nil{t.Fatal("contract identity erased")}
	if got,ok:=NewDynamicValue(first,a);!ok||got!=a{t.Fatal("same contract double packed")}
	if _,ok:=NewDynamicValue(second,a);ok{t.Fatal("unrelated contract accepted")}
}
