package conformance

import (
	"strings"
	"testing"

	"monkey-go/src/engine"
)

const seqImport = `import std.seq as seq;`
const optionImport = `import std.option as opt;`
const searchImport = `import std.search as search;`
const resultImport = `import std.result as res;`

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

func TestSequenceSearch(t *testing.T) {
	checkValue(t, searchImport+`let mut pulls=0
		let items=Iterator.unfold(0,fn(n){pulls+=1;some((n,n+1))})
		let found=search.find(items,fn(n){n==3})
		let first=search.any(items,fn(n){n==0})
		let prefix=search.all(items,fn(n){n<5});
		(found,first,prefix,pulls)`, "(Some(3), true, false, 11)")
	checkValue(t, searchImport+`let empty=range(0).iter()
		fn fail(n:i64){n/0==1}
		(search.find(empty,fail),search.any(empty,fail),search.all(empty,fail))`, "(None, false, true)")
	checkValue(t, searchImport+`let items:[i64?]=[none(),some(1)];search.find(items.iter(),fn(x){!x.isSome()})`, "Some(None)")
	checkValue(t, searchImport+`let items="日本語".iter();
		(search.find(items,fn(c){c=="本"}),search.any(items,fn(c){c=="a"}),search.all(items,fn(c){c.len()==1}))`, "(Some(本), false, true)")
}

func TestStandardTransforms(t *testing.T) {
	checkValue(t, optionImport+`let mut calls=0
		fn backup()->i64?{ calls+=1;some(7) }
		let x=opt.orElse(some(1),backup)
		let y=opt.orElse([0].get(1),backup)
		let z=opt.map([0].get(2),fn(n){n/0});
		(x,y,z,calls,opt.map(x,fn(n){some(n*2)}))`, "(Some(1), Some(7), None, 1, Some(Some(2)))")
	checkValue(t, resultImport+`let a:Result<i64,String>=ok(42)
		let b:Result<i64,String>=err("bad");
		(res.map(a,fn(n){n>0}),res.map(b,fn(n){n/0}),
		res.mapErr(a,fn(e){e.len()/0}),res.mapErr(b,fn(e){e.len()}))`, "(Ok(true), Err(bad), Ok(42), Err(3))")
	checkValue(t, resultImport+`res.mapErr(i64.parse("!"),fn(e){"line 2: "+e})`, "Err(line 2: invalid_syntax)")
}

func TestOptionEvaluatesArgumentsInOrder(t *testing.T) {
	checkValue(t, optionImport+`let mut log=""
		fn initial()->i64?{log+="v";some(42)}
		fn fallback()->fn()->i64?{log+="f";fn(){log+="b";some(7)}}
		let chosen=opt.orElse(initial(),fallback());
		(chosen,log)`, "(Some(42), vf)")
}

func TestSearchStopsOnCallbackError(t *testing.T) {
	got := compareChecked(t, searchImport+`search.find(range(5).iter(),fn(n){print(n);10/(n-2)==10})`)
	if len(got.Diagnostics) != 1 || got.Stdout != "0\n1\n2\n" {
		t.Fatal(got)
	}
	if !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
		t.Fatal(got)
	}
}

func TestTransformDiagnostics(t *testing.T) {
	for _, source := range []string{
		optionImport + `opt.map(some(1),fn(n){n/0})`,
		optionImport + `opt.orElse([1].get(3),fn(){some(1/0)})`,
		resultImport + `res.map(i64.parse("21"),fn(n){n/0})`,
		resultImport + `res.mapErr(i64.parse("!"),fn(msg){msg.len()/0})`,
	} {
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "division by zero") {
			t.Fatal(source, got)
		}
	}
}

func TestStandardModuleDiagnostics(t *testing.T) {
	for _, source := range []string{
		seqImport + `seq.fold([1],0,fn(a,n){a+n})`,
		seqImport + `seq.zip([1],true)`,
		optionImport + `opt.andThen(some(1),fn(n){n+1})`,
		searchImport + `search.find([1],fn(n){true})`,
		searchImport + `search.any([1].iter(),fn(n){n})`,
		searchImport + `search.all("x".iter(),fn(n:i64){true})`,
		optionImport + `opt.map(some(1),fn(n:String){n})`,
		optionImport + `opt.orElse(some(1),fn(){some("a")})`,
		resultImport + `res.map(i64.parse("1"),fn(n:String){n})`,
		resultImport + `res.mapErr(i64.parse("1"),fn(e:Bool){e})`,
		`import std.missing as missing;`, `import std.seq.mk as seq;`, `import std.http as http;`, `import seq as seq;`,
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
		{"sqrt", `import std.math as math;match math.sqrt(1764.0){Ok(v)=>i64(v),Err(_)=>0}`},
		{"bytes", `import std.bytes as b;match b.readU32BE(b.u32BE(42)){Some(v)=>i64(v),None=>0}`},
		{"csv", `import std.csv as csv;match csv.decode("a,b\n1,2\n"){Ok(rows)=>40+rows.len(),Err(_)=>0}`},
		{"json", `import std.json as j;match j.decode("[42,null]"){Ok(j.Value.List(xs))=>40+xs.len(),_=>0}`},
		{"regex", `import std.regex as regex;match regex.isMatch("^[0-9]+$","42"){Ok(true)=>42,_=>0}`},
		{"time", `import std.time as time;match time.parseInstant("1970-01-01T00:00:42Z"){Ok(v)=>v.unixSeconds,_=>0}`},
		{"import", `import std.seq as seq;42`},
		{"fold", `import std.seq as seq;seq.fold(range(7).iter(),21,fn(a,n){a+n})`},
		{"find", `import std.search as search;search.find(range(1000).iter(),fn(n){n>41}).unwrapOr(0)`},
		{"pipeline", `range(1000).iter().filter(fn(n){n>41}).take(1).collect().first().unwrapOr(0)`},
		{"option", `import std.option as option;option.map(some(21),fn(n){n*2}).unwrapOr(0)`},
		{"result", `import std.result as result;result.map(i64.parse("21"),fn(n){n*2}).unwrapOr(0)`},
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
