package cli

import (
	"maps"
	"monkey-go/src/effects"
	"monkey-go/src/internal/editimpact"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"slices"
)

// Only digests and fixed vocabulary cross the persistence boundary. In
// particular Definition.Body contains source and effect witnesses have spans.
func opaque(id editimpact.ID) editimpact.ID {
	return editimpact.ID{Module: fingerprint(id.Module, id.Name)}
}

func redact(graph editimpact.Snapshot) map[string]editimpact.Definition {
	out := make(map[string]editimpact.Definition, len(graph))
	for id, d := range graph {
		d.Body = fingerprint(d.Body)
		d.Signature = fingerprint(d.Signature)
		for i, dep := range d.Uses {
			d.Uses[i] = opaque(dep)
		}
		out[opaque(id).Module] = d
	}
	return out
}

func (s shadowSuite) snapshot() editimpact.Snapshot {
	graph := editimpact.Snapshot{}
	for key, d := range s.Graph {
		graph[editimpact.ID{Module: key}] = d
	}
	return graph
}

func (s suite) project(root *typecheck.Result, modules []typecheck.ModuleSnapshot) editimpact.Project {
	entry := s.mode.modules.Entry
	if entry == "" {
		entry = s.path
	}
	files := map[string]string{entry: s.source}
	for _, m := range modules {
		if src := m.Checked.Analysis.Program.Span().Source; src != nil {
			files[m.Layout.ModulePath()] = src.Text
		}
	}
	return editimpact.Project{Entry: entry, Files: files, Root: root, Modules: modules}
}

func (s suite) plan(tests []semantic.Binding, root *typecheck.Result, modules []typecheck.ModuleSnapshot) {
	p := s.project(root, modules)
	r := s.audit
	r.suite = fingerprint(s.path)
	r.entry = p.Entry
	r.log("shadow suite %.12s\n", r.suite)
	r.selected = map[string]bool{}
	prev := r.before.Suites[r.suite]
	next := shadowSuite{redact(p.TestDefinitions()), map[string]bool{}}
	r.after.Suites[r.suite] = next
	impact := editimpact.Compare(prev.snapshot(), next.snapshot())
	report, err := effects.Analyze(p.Entry, root, modules)
	if err != nil {
		report = nil
	}
	setup := r.setupReason(p, impact, report)
	for _, test := range tests {
		id := effects.ID{Module: p.Entry, Name: test.Symbol.Name}
		reason := r.reason(id, setup, impact, report)
		r.record(id.Name, reason)
	}
}

func (r *shadowRun) setupReason(p editimpact.Project, impact editimpact.Impact, report effects.Report) string {
	if r.disabledAtStart {
		return "reuse disabled"
	}
	if r.force {
		return "forced"
	}
	if r.before.Suites[r.suite].Graph == nil {
		return "no completed baseline"
	}
	if r.before.Profile != r.after.Profile {
		return "profile changed"
	}
	for _, m := range p.Modules {
		if reason := r.initReason(m.Layout.ModulePath(), impact, report); reason != "" {
			return reason
		}
	}
	return r.initReason(p.Entry, impact, report)
}

func (r *shadowRun) initReason(path string, impact editimpact.Impact, report effects.Report) string {
	id := effects.ID{Module: path, Name: effects.Init}
	if reason := impact.Reasons[opaque(editimpact.ID(id))]; reason != "" {
		return "initializer: " + reason
	}
	return r.effectReason(report, id)
}

func (r *shadowRun) reason(id effects.ID, setup string, impact editimpact.Impact, report effects.Report) string {
	if setup != "" {
		return setup
	}
	if reason := impact.Reasons[opaque(editimpact.ID(id))]; reason != "" {
		return reason
	}
	if !r.before.Suites[r.suite].Passed[opaque(editimpact.ID(id)).Module] {
		return "no previous pass"
	}
	return r.effectReason(report, id)
}

func (r *shadowRun) effectReason(report effects.Report, id effects.ID) string {
	summary, ok := report[id]
	if !ok {
		return "missing effect summary"
	}
	// #419 supplies empty stdin and argv and discards stdout. Treat any
	// new effect as uncontrolled until it has an explicit policy.
	if _, unknown := summary[effects.Unknown]; unknown {
		return "uncontrolled unknown"
	}
	for _, kind := range slices.Sorted(maps.Keys(summary)) {
		switch kind {
		case effects.Arguments, effects.Stdin, effects.Stdout, effects.ArithmeticFailure, effects.FileRead:
		default:
			return "uncontrolled " + string(kind)
		}
	}
	return r.inputReason(summary)
}

func (r *shadowRun) inputReason(summary effects.Summary) string {
	if _, reads := summary[effects.FileRead]; !reads {
		return ""
	}
	if r.inputs == "" {
		return "uncontrolled file-read"
	}
	if r.before.Inputs != r.after.Inputs {
		return "fixed inputs changed"
	}
	return ""
}

func (r *shadowRun) always(name string) {
	if r != nil {
		r.selected = map[string]bool{}
		r.record(name, "expected diagnostic")
	}
}

func (r *shadowRun) record(name, reason string) {
	r.total++
	r.selected[name] = reason != ""
	if reason != "" {
		r.candidates++
		r.log("shadow select %s: %s\n", name, reason)
		return
	}
	r.log("shadow omit %s: unchanged pass\n", name)
}
