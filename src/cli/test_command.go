package cli

import (
	"cmp"
	"fmt"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func runTests(args []string, streams Streams, grants runFlags, files fileio.Access) int {
	var paths []string
	for _, arg := range args {
		found, err := testPaths(arg)
		if err != nil {
			return ioFailure(streams.Err, err)
		}
		paths = append(paths, found...)
	}
	slices.Sort(paths)
	status := ExitOK
	for _, path := range slices.Compact(paths) {
		if runWithModules([]string{path}, streams, grants, files) != ExitOK {
			status = ExitFailure
		}
	}
	return status
}

func testPaths(arg string) ([]string, error) {
	info, err := os.Lstat(arg)
	if err != nil {
		return nil, err
	}
	if info.Mode().IsRegular() {
		return []string{arg}, nil
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("expected a regular file or directory: %s", arg)
	}
	entries, err := os.ReadDir(arg)
	if err != nil {
		return nil, err
	}
	return testDirectory(arg, entries)
}

func testDirectory(arg string, entries []os.DirEntry) ([]string, error) {
	var paths []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), "_test.mk") {
			paths = append(paths, filepath.Join(arg, entry.Name()))
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no *_test.mk files in %s", arg)
	}
	return paths, nil
}

type suite struct {
	path, source string
	mode         fileExecution
	streams      Streams
}

func testFile(path string, mode fileExecution, streams Streams) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	s := suite{path, string(data), mode, streams}
	line, _, _ := strings.Cut(s.source, "\n")
	line, _, _ = strings.Cut(line, "\r")
	if want, ok := strings.CutPrefix(strings.TrimSpace(line), "// expect-error"); ok {
		return s.expectError(strings.TrimSpace(want))
	}
	checked := engine.NewTypeSessionWithModules(mode.modules).Analyze(path, s.source)
	if len(checked.Diagnostics) > 0 {
		return s.report("setup", token.Span{}, checked.Diagnostics)
	}
	tests := discoverTests(checked)
	if len(tests) == 0 {
		return s.report("setup", token.Span{}, testFailure(token.Span{}, "no test_ functions found"))
	}
	return s.run(tests, checked)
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

func (s suite) run(tests []semantic.Binding, checked *typecheck.Result) int {
	seen := make(map[string]bool)
	for _, b := range tests {
		name := b.Symbol.Name
		if seen[name] {
			return s.report(name, b.Span, testFailure(b.Span, "duplicate test name"))
		}
		seen[name] = true
		if !validTest(b, checked) {
			return s.report(name, b.Span, testFailure(b.Span, "expected an immutable test_name of type fn() -> Bool or fn() -> Result[Unit, String]"))
		}
	}
	status := ExitOK
	for _, b := range tests {
		if s.report(b.Symbol.Name, b.Span, s.execute(b)) != ExitOK {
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
