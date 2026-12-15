package conformance

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

const seqImport = `let seq=import("std:seq");`
const optionImport = `let opt=import("std:option");`

func TestStandardSequence(t *testing.T) {
	checkValue(t, seqImport+`seq.fold([1,2,3].iter(),"",fn(t,n){t+string(n)})`, "123")
	checkValue(t, seqImport+`seq.fold(range(0).iter(),42,fn(a,n){a/0})`, "42")
	checkValue(t, seqImport+`let mut a=[1,2];let pairs=seq.zip(a,["a","b","c"]);a[0]=7;
		(pairs.take(1).collect(),pairs.collect(),a)`, "([(1, a)], [(1, a), (2, b)], [7, 2])")
	checkValue(t, seqImport+`let empty:[String]=[];seq.zip([1],empty).collect()`, "[]")
	checkValue(t, seqImport+`seq.fold(seq.zip([1,2,3],["a","b"]), "", fn(acc,p){acc+p[1]})`, "ab")
	checkValue(t, seqImport+`seq.fold(Iterator.unfold(1,fn(n){some((n,n+1))}).take(3),0,fn(a,n){a+n})`, "6")
}

func TestStandardOption(t *testing.T) {
	checkValue(t, optionImport+`let mut calls=0
		fn next(x:i64)->String?{calls+=1;some(string(x))}
		let absent:i64?=none();
		(opt.andThen(absent,next),opt.andThen(some(42),next),calls)`, "(None, Some(42), 1)")
	checkValue(t, optionImport+`opt.andThen(some(1),fn(x)->i64?{none()})`, "None")
	checkValue(t, optionImport+seqImport+`opt.andThen(seq.zip([42],["a"]).collect().first(),fn(p){some(p[0])})`, "Some(42)")
}

func TestStandardModuleDiagnostics(t *testing.T) {
	for _, source := range []string{
		seqImport + `seq.fold([1],0,fn(a,n){a+n})`,
		seqImport + `seq.zip([1],true)`,
		optionImport + `opt.andThen(some(1),fn(n){n+1})`,
		`import("std:missing")`, `import("std:seq.mk")`, `import("std:http")`, `import("seq.mk")`,
	} {
		got := compareChecked(t, "print(0);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("unexpected execution: %s %+v", source, got)
		}
	}
	got := compareChecked(t, seqImport+`seq.fold(range(3).iter(),0,fn(n,i){print(i);n+2/(i-1)})`)
	if len(got.Diagnostics) != 1 || got.Stdout != "0\n1\n" {
		t.Fatal(got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
		t.Fatal(got)
	}
}

// Keep the VM program bounded. After the first use, time batches of
// 32 submissions against a session with a checked, initialized module.
func BenchmarkStandardModules(b *testing.B) {
	b.Run("interp", func(b *testing.B) { benchmarkStandardSubmissions(b, checkedInterpreter) })
	b.Run("vm", func(b *testing.B) { benchmarkStandardSubmissions(b, checkedVM) })
}

func benchmarkStandardSubmissions(b *testing.B, newSession Factory) {
	for _, tc := range []struct{ name, source string }{
		{"plain", "42"},
		{"sqrt", `match import("std:math").sqrt(1764.0){Ok(v)=>i64(v),Err(_)=>0}`},
		{"bytes", `let b=import("std:bytes");match b.readU32BE(b.u32BE(42)){Some(v)=>i64(v),None=>0}`},
		{"csv", `match import("std:csv").decode("a,b\n1,2\n"){Ok(rows)=>40+rows.len(),Err(_)=>0}`},
		{"json", `let j=import("std:json");match j.decode("[42,null]"){Ok(j.Value.List(xs))=>40+xs.len(),_=>0}`},
		{"regex", `match import("std:regex").isMatch("^[0-9]+$","42"){Ok(true)=>42,_=>0}`},
		{"time", `match import("std:time").parseInstant("1970-01-01T00:00:42Z"){Ok(v)=>v.unixSeconds,_=>0}`},
		{"import", `import("std:seq");42`},
		{"fold", `import("std:seq").fold(range(7).iter(),21,fn(a,n){a+n})`},
	} {
		b.Run(tc.name+"/fresh", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				requirePerformanceResult(b, newSession(engine.Options{}).Execute("main.mk", tc.source), "INTEGER", "42")
			}
		})
		b.Run(tc.name+"/warm32", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				s := newSession(engine.Options{})
				requirePerformanceResult(b, s.Execute("main.mk", tc.source), "INTEGER", "42")
				b.StartTimer()
				for range 32 {
					requirePerformanceResult(b, s.Execute("main.mk", tc.source), "INTEGER", "42")
				}
			}
		})
	}
}
