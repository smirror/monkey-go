package cli

import (
	"cmp"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"os"
	"slices"
	"strings"
)

type suite struct {
	path, source string
	mode         fileExecution
	streams      Streams
	audit        *shadowRun
}

func testFile(path string, mode fileExecution, streams Streams, audit *shadowRun) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	s := suite{path, string(data), mode, streams, audit}
	line, _, _ := strings.Cut(s.source, "\n")
	line, _, _ = strings.Cut(line, "\r")
	if want, ok := strings.CutPrefix(strings.TrimSpace(line), "// expect-error"); ok {
		audit.always("expect-error")
		return s.expectError(strings.TrimSpace(want))
	}
	session := engine.NewTypeSessionWithModules(mode.modules)
	checked := session.Analyze(path, s.source)
	if len(checked.Diagnostics) > 0 {
		return s.report("setup", token.Span{}, checked.Diagnostics)
	}
	tests := discoverTests(checked)
	if len(tests) == 0 {
		return s.report("setup", token.Span{}, testFailure(token.Span{}, "no test_ functions found"))
	}
	return s.runChecked(tests, checked, session)
}

func discoverTests(checked *typecheck.Result) []semantic.Binding {
	var tests []semantic.Binding
	for _, b := range checked.Analysis.Bindings {
		if b.Kind != semantic.GlobalBinding || b.Symbol.Context != nil {
			continue
		}
		if strings.HasPrefix(b.Symbol.Name, "test_") {
			tests = append(tests, b)
		}
	}
	slices.SortFunc(tests, func(a, b semantic.Binding) int { return cmp.Compare(a.ID, b.ID) })
	return tests
}

func (s suite) runChecked(tests []semantic.Binding, checked *typecheck.Result, session *engine.TypeSession) int {
	seen := make(map[string]bool)
	for _, b := range tests {
		name := b.Symbol.Name
		if seen[name] {
			return s.report(name, b.Span, testFailure(b.Span, "duplicate test name"))
		}
		seen[name] = true
		if !validTest(b, checked) {
			return s.report(name, b.Span, testFailure(b.Span, "expected an immutable test_name of type fn() -> Bool or fn() -> Result<Unit, String>"))
		}
	}
	if s.audit != nil {
		s.plan(tests, checked, session.CheckedModules())
	}
	return s.run(tests)
}

func (s suite) run(tests []semantic.Binding) int {
	status := ExitOK
	for _, b := range tests {
		result := s.report(b.Symbol.Name, b.Span, s.execute(b))
		if s.audit != nil {
			s.audit.observe(b.Symbol.Name, result == ExitOK)
		}
		if result != ExitOK {
			status = ExitFailure
		}
	}
	return status
}

func validTest(b semantic.Binding, checked *typecheck.Result) bool {
	if b.Mutable || b.Symbol.Name == "test_" {
		return false
	}
	typ := checked.Analysis.BindingTypes[b.ID]
	if typ.Kind() != types.Function || len(checked.Quantified[b.ID]) != 0 {
		return false
	}
	if len(typ.Parameters()) != 0 {
		return false
	}
	result := typ.Arguments()[0]
	outcome, _ := types.Apply(types.Result, types.UnitType, types.Text)
	return types.Equal(result, types.Bool) || types.Equal(result, outcome)
}
