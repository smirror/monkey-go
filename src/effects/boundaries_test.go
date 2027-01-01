package effects_test

import (
	"monkey-go/src/effects"
	"testing"
)

func TestResolvedBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         effects.Kind
	}{
		{"shadow prelude", `fn f(){let print=fn(x:i64){x};print(1)}`, ""},
		{"alias", `fn noisy(){print(1)};fn f(){let show=noisy;show()}`, effects.Stdout},
		{"explicit type", `fn log<T>(x:T){print(1);x};fn f(){log<i64>(1)}`, effects.Stdout},
		{"runtime index", `fn f(){(fn(x:i64){x},0)[0](42)}`, effects.Unknown},
		{"unused lazy", `fn ignore(lazy x:i64){42};fn noisy(){print(1);1};fn f(){ignore(noisy())}`, ""},
		{"unused closure", `fn f(){fn inner(){print(42)};1}`, ""},
		{"collection callback", `fn f(){[1,2].map(fn(x:i64){print(x);x})}`, effects.Stdout},
		{"unknown boolean", `fn noisy(){print(1);true};fn f(b:Bool){b||noisy()}`, effects.Stdout},
		{"skip or", `fn noisy(){print(1);true};fn f(){true||noisy()}`, ""},
		{"compound assignment", `fn f(){let mut x=1;x/=0;x}`, effects.ArithmeticFailure},
		{"mutable alias", `fn f(){let mut g=fn(){42};g()}`, effects.Unknown},
		{"mutable read", `let mut counter=0;fn f(){counter}`, effects.StateRead},
		{"mutation through index", `let mut xs=[1,2];fn f(){xs[0]=42}`, effects.StateWrite},
		{"late-bound operator", `fn f(){let mut g=fn(){42};g=fn(){print(1);42};g()}`, effects.Unknown},
		{"stdin", `fn f(){input()}`, effects.Stdin},
		{"argument", `fn f(){args()}`, effects.Arguments},
		{"file write", `fn f(){write_file("path","data")}`, effects.FileWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := inferSummary(t, tc.source, "f")
			if tc.want == "" && len(s) > 0 {
				t.Fatalf("unexpected effects: %v", s)
			}
			if tc.want != "" && len(s[tc.want]) == 0 {
				t.Fatalf("want %s, got %v", tc.want, s)
			}
		})
	}
}

func TestAliasAcrossModules(t *testing.T) {
	files := sources{
		"lib.mk": `fn load(){read_file("data");1};{"fetch":load}`,
		"mid.mk": `import lib as l;let fetch=l.fetch;{"run":fetch}`,
	}
	r := analyzeProject(t, `import mid as m;fn load(){1};fn f(){let g=m.run;g()}`, files)
	caller := effects.ID{Module: inferenceEntry, Name: "f"}
	callee := effects.ID{Module: "lib.mk", Name: "load"}
	s := r[caller]
	path := s[effects.FileRead]
	if len(s) != 1 || len(path) != 2 {
		t.Fatalf("expected only the indirect read: %v", s)
	}
	if path[0].Owner != caller || path[1].Owner != callee {
		t.Fatalf("wrong binding or order: %v", path)
	}
}

func TestWitnessOrder(t *testing.T) {
	const source = `fn first(){print(1)};fn second(){print(2)};fn f(){first();second()}`
	for range 20 {
		p := inferSummary(t, source, "f")[effects.Stdout]
		if len(p) != 2 || p[1].Owner.Name != "first" {
			t.Fatalf("unstable or unordered witness: %v", p)
		}
	}
}
