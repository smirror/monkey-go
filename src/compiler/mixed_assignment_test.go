package compiler_test

import "testing"

func TestVMMixedAssignmentPaths(t *testing.T){
	for _,source:=range []string{
		`let mut a=[20,1];let old=a;a[0]+=22;(a,old)`,
		`let mut a=[1,20];a[-1]+=22;a[1]`,
		`let mut h:HashMap[String,i64]={};h["x"]=40;h["x"]+=2;h["x"]`,
		`struct P{x:i64};let mut a=[P{x:20}];let old=a;a[0].x+=22;(a[0].x,old[0].x)`,
		`struct P{a:Array[i64]};let mut p=P{a:[20]};let old=p;p.a[0]+=22;(p.a[0],old.a[0])`,
		`struct P{x:i64};let mut h={"x":P{x:20}};h["x"].x+=22;h["x"].x`,
		`struct P{h:HashMap[String,i64]};let mut p=P{h:{"x":20}};p.h["x"]+=22;p.h["x"]`,
		`let mut a=[20,1];fn rhs(){a=[100,100];22};a[0]+=rhs();a`,
		`let mut n=0;let mut a=[20];fn index(){n+=1;0};a[index()]+=22;(a,n)`,
		`let mut a=[20];let f=fn(){a[0]+=22};f();a`,
	}{
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}
