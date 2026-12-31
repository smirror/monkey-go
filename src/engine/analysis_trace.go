package engine

import (
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
)

// AnalyzeObserved is Analyze with exclusive load/parse/check transitions.
// A nested import resumes the parent's check. The entry is already loaded.
func (s *TypeSession) AnalyzeObserved(filename, source string, emit func(phase, name string)) *typecheck.Result {
	return s.analyzeTraced(token.Source{Name: filename, Text: source}, emit)
}

type analysisTrace struct {
	entry string
	emit  func(phase, name string)
}

func (t *analysisTrace) phase(phase, name string) {
	if t != nil {
		t.emit(phase, name)
	}
}

func (g *moduleGraph) resumeCheck(importer modulePath) {
	if g.trace == nil {
		return
	}
	// The root's diagnostic filename need not match its logical import path.
	name := string(importer)
	if name == g.options.Entry {
		name = g.trace.entry
	}
	g.trace.emit("check", name)
}
