package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"testing"
)

func TestRecordPathSnapshotMismatch(t *testing.T){
	layout:=recordLayout(t)
	p:=&bytecode.Program{
		Records:[]bytecode.RecordPlan{{Layout:layout,Fields:[]string{"x"}}},
		RecordPaths:[]bytecode.RecordPath{{Slot:0,Steps:[]uint32{0}}},
	}
	m:=machine{program:p,globals:[]object.Object{&object.Integer{Value:1}}}
	m.stack=[]object.Object{&object.Integer{Value:1},&object.Integer{Value:2}}
	if m.commitRecordPath(0)==nil {t.Fatal("non-snapshot committed")}
	if m.globals[0].Inspect()!="1" {t.Fatal("changed root on error")}
	m.stack=[]object.Object{&object.Integer{Value:1}}
	if m.captureRecordPath(0)==nil {t.Fatal("non-record captured")}
	if m.captureRecordPath(0)==nil {t.Fatal("underflow accepted")}
}
