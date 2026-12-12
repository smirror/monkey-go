package typecheck_test

import "testing"

func TestStructPatternTypes(t *testing.T){
	checkType(t,"struct Point{x:i64,y:Bool};let p=new Point{x:42,y:true};let Point{x,y}=p;x","i64")
	checkType(t,"struct Flag{b:Bool};let f=new Flag{b:true};match f{Flag{b:true}=>1,Flag{b:false}=>2}","i64")
	reject(t,"struct A{x:i64};struct B{x:i64};let b=new B{x:1};let A{x}=b","struct destructuring")
	reject(t,"struct A{x:i64};let a=new A{x:1};match a{A{x:0}=>1}","non-exhaustive")
	reject(t,"struct A{x:i64};let a=new A{x:1};match a{A{z}=>1}","unknown or duplicate")
}
