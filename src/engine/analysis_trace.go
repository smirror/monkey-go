package engine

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
