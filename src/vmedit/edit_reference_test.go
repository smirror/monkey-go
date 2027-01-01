package vmedit

import (
	"encoding/json"
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/internal/editfixture"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

func editOptions(files map[string]string) engine.ModuleOptions {
	return engine.ModuleOptions{Entry: "main.mk", Source: editfixture.Sources(files)}
}

func editProject(edit string) map[string]string {
	return editfixture.Project(edit)
}

type editStep struct {
	name  string
	files map[string]string
}

func editSequence() []editStep {
	steps := []editStep{{"initial", editProject("none")}}
	steps = append(steps, editStep{"none", editProject("none")})
	for _, name := range []string{"comment", "leaf", "shared"} {
		steps = append(steps, editStep{name, editProject(name)}, editStep{"undo-" + name, editProject("none")})
	}
	return append(steps,
		editStep{"public", editProject("public")}, editStep{"shifted", editProject("shifted")},
		editStep{"fixed", editProject("none")},
		editStep{"add", declarationEdit("1")},
		editStep{"change", declarationEdit("2")},
		editStep{"delete", declarationEdit("")},
		editStep{"restore", editProject("none")},
	)
}

// Insert both an unused private declaration and one reached through scale.
// Deletion leaves the call in place: a stale binding must not satisfy it.
func declarationEdit(delta string) map[string]string {
	files := editProject("none")
	leaf := strings.Replace(files["leaf.mk"], "x * 2", "adjust(x * 2)", 1)
	if delta != "" {
		leaf = "fn unused(x:i64)->i64 { x - " + delta + " }\n" +
			"fn adjust(x:i64)->i64 { x + " + delta + " }\n" + leaf
	}
	files["leaf.mk"] = leaf
	return files
}

// Like #658's JIT test-only observation, but retain every diagnostic, including
// its source snapshot, complete span and stack, independently of pointer identity.
type editObservation struct {
	Kind, Value, Reports string
	Line, Column         int
}

func observeEdit(typ string, value string, reports []diagnostic.Diagnostic) editObservation {
	o := editObservation{Kind: typ, Value: value}
	if len(reports) == 0 {
		return o
	}
	data, err := json.Marshal(reports)
	if err != nil {
		panic(err)
	}
	o.Kind = string(reports[0].Kind)
	o.Line, o.Column = reports[0].Span.Start.Line, reports[0].Span.Start.Column
	o.Reports = string(data)
	return o
}

type countingSource struct {
	engine.ModuleSource
	reads int
}

func (s *countingSource) ReadText(name string) (string, fileio.Failure) {
	s.reads++
	return s.ModuleSource.ReadText(name)
}

func referenceEdit(t *testing.T, files map[string]string) editObservation {
	t.Helper()
	r := runFullEdit(t, files)
	return observeEdit(r.Type, r.Value, r.Diagnostics)
}

func runReferenceEdit(t *testing.T, files map[string]string) (editObservation, editWork) {
	t.Helper()
	options := editOptions(files)
	source := &countingSource{ModuleSource: options.Source}
	options.Source = source
	text, failure := source.ReadText(options.Entry)
	if failure != "" {
		t.Fatal(failure)
	}
	var counts editWork
	var parsing string
	s := engine.NewTypeSessionWithModules(options)
	root := s.AnalyzeObserved(options.Entry, text, func(phase, name string) {
		// Count retries of rejected modules, but not a parent resuming its check.
		if phase == "parse" {
			counts.Parsed++
			parsing = name
			return
		}
		if phase == "check" && parsing == name {
			counts.Checked++
		}
		parsing = ""
	})
	r, images := finishFullEdit(s, root)
	counts.Loaded, counts.Compiled = source.reads, images
	counts.CompiledBodies = r.Stats.CompiledBodies
	return observeEdit(r.Type, r.Value, r.Diagnostics), counts
}

func finishFullEdit(s *engine.TypeSession, root *typecheck.Result) (EditResult, int) {
	if len(root.Diagnostics) != 0 {
		return EditResult{Diagnostics: root.Diagnostics}, 0
	}
	var c compiler.Session
	program, reports := c.CompileWithModules(root, s.CheckedModules())
	if len(reports) != 0 {
		return EditResult{Diagnostics: reports}, 0
	}
	images := 1 + len(program.Modules)
	result := vm.Run(program)
	if len(result.Diagnostics) != 0 {
		return EditResult{Diagnostics: result.Diagnostics}, images
	}
	r := observedValue(root, result)
	r.Stats.CompiledBodies = len(program.Functions)
	return r, images
}

func expectedEdit(step editStep) editObservation {
	span := func(name string, offset, line, column, width int) token.Span {
		return token.Span{
			Source: &token.Source{Name: name, Text: step.files[name]},
			Start:  token.Position{Offset: offset, Line: line, Column: column},
			End:    token.Position{Offset: offset + width, Line: line, Column: column + width},
		}
	}
	var d diagnostic.Diagnostic
	switch step.name {
	case "public", "shifted":
		d.Kind, d.Message = "type", "cannot assign i64 to String"
		d.Span = span("right.mk", 59, 2, 40, 1)
		if step.name == "shifted" {
			d.Span = span("right.mk", 79, 3, 40, 1)
		}
		d.Stack = []diagnostic.Frame{{Name: "import", Span: span("main.mk", 18, 2, 1, 12)}}
	case "delete":
		d.Kind, d.Message = "semantic", "identifier not found: adjust"
		d.Span = span("leaf.mk", 23, 1, 24, 6)
		d.Stack = []diagnostic.Frame{
			{Name: "import", Span: span("left.mk", 20, 2, 1, 11)},
			{Name: "import", Span: span("main.mk", 0, 1, 1, 11)},
		}
	default:
		values := map[string]string{
			"initial": "32", "none": "32", "comment": "32", "leaf": "42", "shared": "34",
			"fixed": "32", "add": "33", "change": "34", "restore": "32",
			"undo-comment": "32", "undo-leaf": "32", "undo-shared": "32",
		}
		return editObservation{Kind: "i64", Value: values[step.name]}
	}
	return observeEdit("", "", []diagnostic.Diagnostic{d})
}

func expectedFullWork(name string) editWork {
	switch name {
	case "public", "shifted":
		return editWork{Loaded: 6, Parsed: 6, Checked: 6}
	case "delete":
		return editWork{Loaded: 9, Parsed: 9, Checked: 9}
	case "add", "change":
		return editWork{Loaded: 5, Parsed: 5, Checked: 5, Compiled: 5, CompiledBodies: 10}
	default:
		return editWork{Loaded: 5, Parsed: 5, Checked: 5, Compiled: 5, CompiledBodies: 8}
	}
}

func TestEditReference(t *testing.T) {
	for _, step := range editSequence() {
		t.Run(step.name, func(t *testing.T) {
			got, counts := runReferenceEdit(t, step.files)
			if plain := referenceEdit(t, step.files); plain != got {
				t.Errorf("observed %+v, plain %+v", got, plain)
			}
			wantCounts := expectedFullWork(step.name)
			if counts != wantCounts {
				t.Errorf("full work: %+v, want %+v", counts, wantCounts)
			}
			if want := expectedEdit(step); got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
