package engine

import (
	"fmt"
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/internal/editimpact"
	"monkey-go/src/token"
	"monkey-go/src/vm"
	"testing"
)

type editBuild struct {
	project editimpact.Project
	result  string
	images  int
}

// A fresh compiler and VM are deliberate: this measures replacing source,
// not appending another submission to a REPL. No instrumentation is needed
// to obtain the reference result.
func rebuild(t *testing.T, files map[string]string, trace *editMeter) editBuild {
	t.Helper()
	trace.start("load", "main.mk")
	options := editOptions(files)
	text, failure := options.Source.ReadText(options.Entry)
	if failure != "" {
		t.Fatal(failure)
	}
	trace.start("setup", options.Entry)
	s := NewTypeSessionWithModules(options)
	var hook func(string, string)
	if trace != nil {
		hook = trace.start
	}
	root := s.analyzeTraced(token.Source{Name: options.Entry, Text: text}, hook)
	if len(root.Diagnostics) != 0 {
		trace.stop()
		return editBuild{result: editFailure(t, root.Diagnostics)}
	}
	modules := s.CheckedModules()
	trace.start("compile", options.Entry)
	var c compiler.Session
	program, reports := c.CompileWithModules(root, modules)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	trace.start("startup", options.Entry)
	result := vm.Run(program)
	trace.stop()
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	return editBuild{
		project: editimpact.Project{Entry: options.Entry, Files: files, Root: root, Modules: modules},
		result:  root.Type.String() + ":" + result.Value.Inspect(),
		images:  1 + len(program.Modules),
	}
}

func editFailure(t *testing.T, ds []diagnostic.Diagnostic) string {
	t.Helper()
	if len(ds) != 1 {
		t.Fatal(ds)
	}
	d := ds[0]
	pos := d.Span.Start
	return fmt.Sprintf("%s:%s:%d:%d:%s", d.Kind, d.Span.Source.Name, pos.Line, pos.Column, d.Message)
}

func (b editBuild) snapshot(mode string) editimpact.Snapshot {
	if b.project.Root == nil {
		return nil // rejected edits cannot supply a trusted dependency graph
	}
	switch mode {
	case "module":
		return b.project.ByModule()
	case "definition":
		return b.project.Definitions()
	default:
		panic(mode)
	}
}
