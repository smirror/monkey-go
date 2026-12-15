package object

import (
	"monkey-go/src/types"
	"testing"
)

func TestEnumPayloadIdentityAndEquality(t *testing.T) {
	variants:=[]types.Variant{{Name:"None"},{Name:"Pair",Payload:[]*types.Type{types.I64,types.Text}}}
	layout,_:=types.NewEnum("Event",variants)
	other,_:=types.NewEnum("Event",variants)
	values:=[]Object{&Integer{Value:42},&String{Value:"hi"}}
	value,ok:=NewEnum(layout,"Pair",values)
	if !ok || value.Type()!=ENUM_OBJ || value.Inspect()!="Event.Pair(42, hi)" {t.Fatal("enum construction failed")}
	values[0]=&Integer{Value:0}
	owner,tag,parts:=value.Parts()
	if owner!=layout || tag!="Pair" {t.Fatal("incorrect enum identity")}
	if len(parts)!=2 {t.Fatal("incorrect enum payload")}
	parts[0]=&Integer{Value:0}
	payload,ok:=value.Match(layout,"Pair")
	if !ok || payload[0].Inspect()!="42" {t.Fatal("payload alias")}
	payload[0]=&Integer{Value:99}
	if value.Inspect()!="Event.Pair(42, hi)" {t.Fatal("match leaked payload storage")}
	same,_:=NewEnum(layout,"Pair",[]Object{&Integer{Value:42},&String{Value:"hi"}})
	differentTag,_:=NewEnum(layout,"None",nil)
	differentLayout,_:=NewEnum(other,"Pair",[]Object{&Integer{Value:42},&String{Value:"hi"}})
	for _,tc:=range []struct{value Object;want bool}{{same,true},{differentTag,false},{differentLayout,false},{&Integer{},false}} {
		got,err:=EqualValues(value,tc.value)
		if err!=nil || got!=tc.want {t.Fatalf("equality %v, %v",got,err)}
	}
	if _,ok:=value.Match(other,"Pair");ok {t.Fatal("matched unrelated enum")}
	if _,ok:=value.Match(layout,"None");ok {t.Fatal("matched wrong variant")}
	if differentTag.Inspect()!="Event.None" {t.Fatal("nullary inspect")}
	for _,tc:=range []struct{layout *types.Type;tag string;values []Object}{
		{nil,"Pair",nil},{types.I64,"Pair",nil},{layout,"Missing",nil},{layout,"None",values},
		{layout,"Pair",[]Object{nil,&String{}}},{layout,"Pair",[]Object{&Null{},&String{}}},
		{layout,"Pair",[]Object{&Error{},&String{}}},
	} {
		if _,ok:=NewEnum(tc.layout,tc.tag,tc.values);ok {t.Fatal("invalid host enum accepted")}
	}
}
