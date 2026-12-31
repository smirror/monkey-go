package typecheck_test

import "testing"

func TestDefinedScalarTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`type Email String;let e:Email="a";e+"b"`, "Email"},
		{`type Email String;let e=Email("a");"b"+e`, "Email"},
		{`type Email String;type Verified Email;let e:Verified="a";string(Email(e))`, "String"},
		{`type Flag Bool;let f:Flag=true;f==true`, "Bool"},
		{`type Flag Bool;let f=Flag(true);Bool(f)`, "Bool"},
		{`type Email String;let h:HashMap<Email,i64>={"a":42};h.get("a")`, "Option<i64>"},
		{`type Score u8;type Verified Score;let s:Verified=42;s+1`, "Verified"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestDefinedScalarRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`type Email String;let s="a";let e:Email=s`, "cannot assign"},
		{`type Email String;let s="a";Email("a")==s`, "operator"},
		{`type Email String;type Name String;Email("a")+Name("b")`, "operator"},
		{`type Email String;type Verified Email;let s="a";Verified(s)`, "cannot convert"},
		{`type Email String;type Verified Email;string(Verified("a"))`, "cannot convert"},
		{`type Flag Bool;let f:Flag=true;if f{1}else{0}`, "cannot assign"},
		{`type Flag Bool;let f:Flag=true;!f`, "cannot assign"},
		{`Bool(1)`, "cannot convert"},
		{`type Flag Bool;let f=Flag(1)`, "cannot convert"},
		{`type Name String;const x:Name="a";x=Name("b")`, "immutable binding"},
		{`type Name String;let n=Name("a");n-Name("b")`, "operator"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
