package engine

import "testing"

func TestDefinedStringAndBool(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Email String;type UserName String;let a:Email="a";let b=Email("b");(a+b,"c"+a,a=="a")`, "(Email(ab), Email(ca), true)")
	executeTypedWant(t, s, `(string(a),string(b),Email(a),some(a),[a].get(0).unwrapOr(a))`, "(a, b, Email(a), Some(Email(a)), Email(a))")
	executeTypedWant(t, s, `method Email.size(self){string(self).len()};a.size()`, "1")
	executeTypedWant(t, s, `type Flag Bool;let f:Flag=true;let g=Flag(false);(f==true,false==g,Bool(f),if Bool(g){1}else{2})`, "(true, true, true, 2)")
	executeTypedWant(t, s, `let mut f2=f;let before=f2;f2=false;(before,f2)`, "(Flag(true), Flag(false))")
	typedFailureWant(t, s, `UserName("b").size()`, "unknown method")
	typedFailureWant(t, s, `let text="a";a+text`, "operator")
}
func TestDefinedChainedScalarValues(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Score u8;type Verified Score;let a:Verified=20;let b=Verified(Score(22));(a+b,Score(a),u8(Score(b)))`, "(Verified(Score(42)), Score(20), 22)")
	executeTypedWant(t, s, `type Label String;type SafeLabel Label;let x:SafeLabel="a";let y=SafeLabel("b");(x+y,string(Label(x)),x=="a")`, "(SafeLabel(Label(ab)), a, true)")
	executeTypedWant(t, s, `let xs:Array<SafeLabel>=["a","b"];xs.map(fn(x){x+"!"})`, "[SafeLabel(Label(a!)), SafeLabel(Label(b!))]")
	typedFailureWant(t, s, `let max:Verified=255;max+1`, "overflow")
	typedFailureWant(t, s, `u8(a)`, "cannot convert")
}
func TestDefinedScalarHashMap(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Email String;type Verified Email;type Flag Bool;let h={Email("z"):1,"z":2,Email("a"):3,Verified("a"):4,true:5,Flag(false):6};(h.keys(),h.values())`, "([true, Flag(false), z, Email(a), Email(z), Verified(Email(a))], [5, 6, 2, 3, 1, 4])")
	executeTypedWant(t, s, `let mut h2:HashMap<Email,i64>={"x":1};let old=h2;h2["x"]=42;(old["x"],h2.get("x"))`, "(1, Some(42))")
	executeTypedWant(t, s, `let a:Array<Email>=["x"];let b:Array<Verified>=["x"];a==b`, "false")
}
