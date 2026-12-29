package conformance

import "testing"

func TestHashMapValueMethods(t *testing.T) {
	checkValue(t, `let a={"a":1,"b":2};let b={"b":42,"c":3}
 let merged=a.merge(b);
 (merged.remove("a").entries(),a.entries(),b.entries(),merged.entries())`, "([(b, 42), (c, 3)], [(a, 1), (b, 2)], [(b, 42), (c, 3)], [(a, 1), (b, 42), (c, 3)])")
	checkValue(t, `let a:HashMap<String,Option<i64>>={"n":some(42)}
 let b=a.merge({"n":none()});
 (b.get("n"),b.contains("n"),b.contains("k"),b.remove("n").contains("n"))`, "(Some(None), true, false, false)")
	checkValue(t, `let a={1:[1]};let b={1:[2]}
 let mut c=a.merge(b);c[1,0]=42
 let mut d=a.remove(2);d[1,0]=3;
 (a.values(),b.values(),c.values(),d.values())`, "([[1]], [[2]], [[42]], [[3]])")
	checkValue(t, `let a={1:42};let empty:HashMap<i64,i64>={};
 (empty.merge(a)==a,a.merge({})==a,a.remove(1)==empty,a.remove(2)==a)`, "(true, true, true, true)")
}

func TestHashKeyIdentity(t *testing.T) {
	checkValue(t, `type User i64;type Order i64
 let user=User(1);let order=Order(1);let m={user:"u",order:"o",1:"plain"};
 (m.contains(user),m.remove(order).values(),m.remove(user).contains(order))`, "(true, [plain, u], true)")
	checkValue(t, `let m:HashMap<u128,String>={18446744073709551617:"a",1:"b"};
 (m.contains(18446744073709551617),m.remove(1).values())`, "(true, [a])")
	checkValue(t, `let m:HashMap<u8,i64>={1:42};m.merge({2:3}).remove(1).entries()`, "[(2, 3)]")
	checkValue(t, `let m={1:"a",true:"b","s":"c"};(m.contains(true),m.remove(true).entries())`, "(true, [(1, a), (s, c)])")
}

func TestHashEvaluationOrder(t *testing.T) {
	checkValue(t, `let mut log=""
 fn read(k:String,n:i64){log+=k;{k:n}}
 fn key(){log+="x";"a"}
 let m=read("a",1).merge(read("b",2)).remove(key());
 (log,m.entries())`, "(abx, [(b, 2)])")
	checkValue(t, `let mut table = {1:10}
 fn change(){table[1]=20;{2:30}}
 let merged=table.merge(change());(merged.values(),table.values())`, "([10, 30], [20])")
	got := compareChecked(t, `fn later(){print(1);{1:1}}
 {1:1/0}.merge(later())`)
	if len(got.Diagnostics) != 1 || got.Stdout != "" {
		t.Fatal(got)
	}
}

func TestHashMapValueRejections(t *testing.T) {
	for _, source := range []string{
		`{1:2}.remove("key")`, `{"x":2}.contains(42)`, `{1:2}.merge({true:2})`,
		`{1:2}.merge({1:false})`, `{1:2}.merge(1)`, `{1:2}.remove([])`,
		`[1].remove(0)`, `[1].merge([2])`, `{1:2}.merge()`, `{1:2}.contains(1,2)`,
		`type Key i64;let m:HashMap<Key,i64>={1:2};let k:i64=1;m.contains(k)`,
		`let m:HashMap<u8,i64>={1:1};m.remove(256)`,
	} {
		out := compareChecked(t, "print(1);"+source)
		if len(out.Diagnostics) == 0 || out.Stdout != "" {
			t.Fatal(source, out)
		}
	}
}
