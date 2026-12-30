package compiler_test

import "testing"

func TestVMRecordAssignments(t *testing.T) {
	for _, source := range []string{
		`struct P{x:i64,y:i64}; let mut p=P{x:1,y:2}; let original=p; let result=(p.x=42); (p.x,p.y,original.x,result)`,
		`struct P{x:i64}; let mut p=P{x:20}; p.x+=22; p.x`,
		`struct P{x:i64}; struct Q{p:P}; let mut q=Q{p:P{x:20}}; let original=q; q.p.x+=22; (q.p.x,original.p.x)`,
		`struct P{x:i64,y:i64}; let mut p=P{x:20,y:1}; fn rhs(){p=P{x:100,y:100};22}; p.x+=rhs(); (p.x,p.y)`,
		`struct P{x:i64}; let mut p=P{x:1}; let f=fn(){p.x+=1}; f(); f(); p.x`,
		`struct P{x:i64}; let mut p=P{x:1}; p.x=(p.x=20)+22; p.x`,
		`struct Box<T>{value:T}; let mut b=Box<i64>{value:20}; b.value+=22; b.value`,
	} {
		t.Run(source, func(t *testing.T) { assertDestructureParity(t, source) })
	}
}
