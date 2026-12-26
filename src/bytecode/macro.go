package bytecode

import (
	"fmt"
	"monkey-go/src/diagnostic"
)

// MacroSite covers inlined instructions [Start, End). Outer sites come
// first, even when nested macros compile to exactly the same instructions.
type MacroSite struct {
	Start, End int
	Frame      diagnostic.Frame
}

func (s MacroSite) valid(last, count int) bool {
	if s.Start < last || s.Frame.Name == "" {
		return false
	}
	return s.Start < s.End && s.End <= count
}

func (p *Program) validateMacroSites(count int) error {
	var ends []int
	last := 0
	for _, site := range p.MacroSites {
		if !site.valid(last, count) {
			return fmt.Errorf("invalid macro source range")
		}
		last = site.Start
		for len(ends) > 0 && site.Start >= ends[len(ends)-1] {
			ends = ends[:len(ends)-1]
		}
		if len(ends) > 0 && site.End > ends[len(ends)-1] {
			return fmt.Errorf("overlapping macro source ranges")
		}
		if len(ends) >= MaxCallDepth {
			return fmt.Errorf("macro source range nesting limit exceeded")
		}
		ends = append(ends, site.End)
	}
	return nil
}
