package lsp

import (
	"maps"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type document struct {
	uri, name, text string
	version         int
	module          bool
	reads           map[string]bool
	session         *engine.TypeSession
	result          *typecheck.Result
}

type workspace struct {
	root *os.Root
	open map[string]*document
}

func (w *workspace) document(uri string) *document {
	d := w.open[logicalName(w.root, uri)]
	if d == nil || d.uri != uri {
		return nil
	}
	return d
}

func (w *workspace) uri(name string) string {
	if d := w.open[name]; d != nil {
		return d.uri
	}
	if w.root == nil || strings.HasPrefix(name, "std:") {
		return ""
	}
	return fileURI(filepath.Join(w.root.Name(), filepath.FromSlash(name)))
}

type sources struct {
	*workspace
	reads map[string]bool
}

// Record failed reads too. Opening a previously missing dependency must
// clear diagnostics in its importers.
func (s sources) ReadText(name string) (string, fileio.Failure) {
	s.reads[name] = true
	if d := s.open[name]; d != nil {
		return d.text, ""
	}
	return (fileio.Access{Root: s.root, Read: true}).ReadText(name)
}

func (w *workspace) analyze(d *document, module bool) {
	d.module = module
	d.reads = make(map[string]bool)
	var options engine.ModuleOptions
	if w.root != nil {
		options.Source = sources{w, d.reads}
		if !module {
			options.Entry = d.name
		}
	}
	d.session = engine.NewTypeSessionWithModules(options)
	if module {
		d.result = d.session.AnalyzeModule(d.name)
		delete(d.reads, d.name)
	} else {
		d.result = d.session.Analyze(d.name, d.text)
	}
}

func (d *document) affected(changed string) bool {
	return changed == "" || changed == d.name || d.reads[changed]
}

// Keep module semantics until close. An incomplete edit in the importer
// may temporarily hide its imports, without changing the library's role.
func (w *workspace) refresh(changed string) []*document {
	names := slices.Sorted(maps.Keys(w.open))
	dirty := map[string]bool{}
	modules := map[string]bool{}
	for _, name := range names {
		d := w.open[name]
		if d.affected(changed) {
			w.analyze(d, d.module)
			dirty[name] = true
		}
		maps.Copy(modules, d.reads)
	}
	var out []*document
	for _, name := range names {
		d := w.open[name]
		if modules[name] && !d.module {
			w.analyze(d, true)
			dirty[name] = true
		}
		if dirty[name] {
			out = append(out, d)
		}
	}
	return out
}
