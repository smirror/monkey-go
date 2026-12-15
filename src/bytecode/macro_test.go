package bytecode

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"slices"
	"testing"
)

func TestMacroSourceMap(t *testing.T) {
	site := func(start, end int) MacroSite {
		return MacroSite{Start: start, End: end, Frame: diagnostic.Frame{Name: "m"}}
	}
	code, err := Encode(slices.Repeat([]Instruction{{Op: Halt}}, 5))
	if err != nil {
		t.Fatal(err)
	}
	program := Program{Version: Version, Code: code, Spans: make([]token.Span, 5)}
	program.MacroSites = []MacroSite{site(0, 4), site(0, 4), site(1, 2), site(2, 4), site(4, 5)}
	if err := program.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, sites := range [][]MacroSite{
		{site(-1, 1)}, {site(0, 6)}, {site(2, 2)}, {{Start: 1, End: 2}},
		{site(1, 3), site(0, 1)}, {site(0, 2), site(1, 3)},
		slices.Repeat([]MacroSite{site(0, 1)}, MaxCallDepth+1),
	} {
		program.MacroSites = sites
		if program.Validate() == nil {
			t.Fatal("accepted invalid macro source ranges", sites)
		}
	}
}
