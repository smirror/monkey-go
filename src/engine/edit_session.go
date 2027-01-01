package engine

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/fileio"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"slices"
)

// EditChecker stages complete, in-memory project replacements, not REPL
// submissions. Serialize calls. A value copy stages a downstream transaction.
type EditChecker struct{ last *editImage }

// EditRequest supplies immutable logical paths and contents for one call.
// Configuration partitions builds by the host's compiler/target profile.
type EditRequest struct {
	Entry         string
	Files         map[string]string
	Configuration string
}

type editFiles map[string]string

func (f editFiles) ReadText(name string) (string, fileio.Failure) {
	text, ok := f[name]
	if !ok {
		return "", fileio.NotFound
	}
	return text, ""
}

// EditWork counts attempts (including failed probes), not just unique paths.
type EditWork struct {
	Loaded, Parsed, Checked, ReusedChecks []string
	Misses                                map[string]string
	Fallback                              string
}

// EditAnalysis shares immutable checked analysis with a backend, just like
// TypeSession.CheckedModules. Identical is true only for a complete hit.
type EditAnalysis struct {
	Root        *typecheck.Result
	Modules     []CheckedModuleSnapshot
	Diagnostics []diagnostic.Diagnostic
	Work        EditWork
	Identical   bool
	Cacheable   bool
}

// SourceBytes counts the last retained snapshot's source text, not heap size.
func (s EditChecker) SourceBytes() int {
	if s.last == nil {
		return 0
	}
	return s.last.sourceBytes
}

func (s *EditChecker) Check(req EditRequest) EditAnalysis {
	text, ok := req.Files[req.Entry]
	if !ok || !validModulePath(req.Entry) {
		return EditAnalysis{Diagnostics: moduleReports(token.Span{}, "missing or invalid entry: %s", req.Entry)}
	}
	stats := EditWork{Misses: make(map[string]string)}
	options := ModuleOptions{Entry: req.Entry, Source: editFiles(req.Files)}
	key := currentEditKey(req)
	old := s.candidate(key, &stats)
	if old != nil && old.exactOnly {
		if old.unchanged(req.Files) {
			stats.Loaded = slices.Clone(old.order)
			stats.ReusedChecks = slices.Clone(old.order)
			return old.analysis(stats, true)
		}
		old = nil
		stats.Fallback = "non-scalar dependencies"
	}
	pass := newEditPass(options, old, key, &stats)
	return s.build(pass, text)
}

func newEditPass(options ModuleOptions, old *editImage, key editKey, stats *EditWork) *editPass {
	p := &editPass{old: old, graph: newModuleGraph(options), stats: stats}
	p.next = &editImage{key: key, units: make(map[modulePath]*editUnit)}
	p.graph.edit = p
	p.graph.trace = &analysisTrace{entry: options.Entry, emit: p.phase}
	return p
}

func (s *EditChecker) build(p *editPass, text string) EditAnalysis {
	p.phase("load", p.graph.options.Entry)
	root := p.analyze(token.Source{Name: p.graph.options.Entry, Text: text})
	if len(root.Diagnostics) != 0 {
		return EditAnalysis{Diagnostics: root.Diagnostics, Work: *p.stats}
	}
	image := p.next
	image.root = root
	image.modules = (&TypeSession{modules: p.graph}).CheckedModules()
	for _, name := range p.graph.order {
		image.order = append(image.order, string(name))
	}
	image.order = append(image.order, p.graph.options.Entry)
	s.last = nil
	if !image.uncacheable {
		image.checksum = image.fingerprint()
		s.last = image
	}
	return image.analysis(*p.stats, len(p.stats.Parsed) == 0)
}

func (i *editImage) analysis(work EditWork, identical bool) EditAnalysis {
	return EditAnalysis{Root: i.root, Modules: slices.Clone(i.modules), Work: work, Identical: identical, Cacheable: !i.uncacheable}
}
