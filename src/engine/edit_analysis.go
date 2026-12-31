package engine

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
)

// A dependency summary is ordered and retains the exact namespace objects
// referenced by the accepted analysis. Spelling alone cannot identify them.
type editImport struct {
	literal string
	layout  *types.Type
}

type editUnit struct {
	text     string
	checksum uint32
	imports  []editImport
	plan     *checkedModule // nil for the entry
}

// A pass never seeds the new graph with old plans. In particular, removing an
// import must also remove its initializer and ambient declarations.
type editPass struct {
	graph   *moduleGraph
	old     *editImage
	next    *editImage
	stats   *EditWork
	parsing string
}

func (p *editPass) phase(phase, name string) {
	switch phase {
	case "load":
		p.stats.Loaded = append(p.stats.Loaded, name)
	case "parse":
		p.stats.Parsed = append(p.stats.Parsed, name)
	case "check":
		if p.parsing == name {
			p.stats.Checked = append(p.stats.Checked, name)
		}
	}
	// Do not count resuming a parent after a nested import as a new check.
	p.parsing = ""
	if phase == "parse" {
		p.parsing = name
	}
}

func (p *editPass) recordImports(path modulePath, resolve typecheck.ImportResolver) typecheck.ImportResolver {
	return func(name string, site token.Span) (*types.Type, []diagnostic.Diagnostic) {
		layout, reports := resolve(name, site)
		if len(reports) == 0 {
			u := p.next.units[path]
			u.imports = append(u.imports, editImport{name, layout})
		}
		return layout, reports
	}
}

// Resolve through the normal cycle/depth and path checks, in the order the
// checker actually requested the imports. If an import fails, let the real
// checker report it with its current span and stack. Disable further probes
// for this pass to avoid recursively retrying a broken dependency chain.
func (p *editPass) replay(path modulePath, u *editUnit) bool {
	resolve := p.graph.importer(path)
	for _, dep := range u.imports {
		layout, reports := resolve(dep.literal, token.Span{})
		if len(reports) != 0 {
			p.old = nil
			return false
		}
		if layout != dep.layout {
			return false
		}
	}
	return true
}

func (p *editPass) lookup(path modulePath, text string) (*editUnit, bool) {
	unit := &editUnit{text: text}
	p.next.units[path] = unit
	p.next.sourceBytes += len(text)
	// Macro registration and expansion happen before checked imports.
	// Without provenance do not publish a reusable graph for such inputs.
	if strings.Contains(text, "macro") {
		p.next.uncacheable = true
	}
	old := p.previous(path)
	var reason string
	switch {
	case old == nil:
		reason = "new source"
	case old.text != text:
		reason = "source changed"
	case !p.replay(path, old):
		reason = "dependency changed"
	default:
		p.next.units[path] = old
		p.stats.ReusedChecks = append(p.stats.ReusedChecks, string(path))
		return old, true
	}
	p.stats.Misses[string(path)] = reason
	return unit, false
}

func (p *editPass) previous(path modulePath) *editUnit {
	if p.old == nil {
		return nil
	}
	return p.old.units[path]
}

func (p *editPass) module(path modulePath, text string) (*checkedModule, []diagnostic.Diagnostic) {
	u, hit := p.lookup(path, text)
	if hit {
		return u.plan, nil
	}
	plan, reports := p.graph.checkSource(path, text)
	if len(reports) != 0 {
		return nil, reports
	}
	u.plan = plan
	// Pin only a proven scalar interface, never the old code or positions.
	if !editSurfaceEligible(plan) {
		p.next.exactOnly = true
	}
	if p.next.exactOnly || p.next.uncacheable {
		return plan, nil
	}
	if old := p.previous(path); old != nil && sameEditSurface(old.plan, plan) {
		plan.layout = old.plan.layout
	}
	return plan, nil
}

func (p *editPass) analyze(text string) *typecheck.Result {
	name := p.graph.options.Entry
	path := modulePath(name)
	if _, hit := p.lookup(path, text); hit {
		return p.old.root
	}
	deps := p.graph.dependencies(path)
	root, _ := analyzeSubmissionTraced(token.Source{Name: name, Text: text}, newTypeState(), object.NewEnvironment(), deps, p.graph.trace)
	return root
}
