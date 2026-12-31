package engine

import (
	"fmt"
	"monkey-go/src/builtin"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/fileio"
	"monkey-go/src/object"
	"unicode/utf8"
)

// ModuleSource reads a root-relative logical .mk path. The implementation
// is a host capability, not a process-global filesystem. fileio.Access with
// a read grant and os.Root is the standard filesystem adapter.
type ModuleSource interface {
	ReadText(name string) (string, fileio.Failure)
}

type ModuleOptions struct {
	Source ModuleSource
	// Entry identifies the main source relative to Source's logical root.
	// Empty means imports in the main session resolve from the root (REPL).
	// Execute's filename remains diagnostic metadata, never a filesystem grant.
	Entry string
}

// modulePath is a normalized logical path relative to the module root.
type modulePath string

const maxModuleDepth = 64

type moduleLoader struct {
	options    ModuleOptions
	runtime    evaluator.RuntimeOptions
	host       builtin.I64Host
	ready      map[modulePath]object.Object
	loading    map[modulePath]bool
	checked    *moduleGraph        // non-nil only in typed sessions
	methodRoot *object.Environment // shares only the nominal registry
}

func newModuleLoader(options ModuleOptions, runtime evaluator.RuntimeOptions) *moduleLoader {
	return &moduleLoader{
		options: options,
		runtime: runtime,
		ready:   make(map[modulePath]object.Object),
		loading: make(map[modulePath]bool),
	}
}

func (l *moduleLoader) environment(importer modulePath) *object.Environment {
	options := l.runtime
	options.Import = func(name string) object.Object {
		return l.load(importer, name)
	}
	env := evaluator.NewRuntimeEnvironmentWithOptions(options)
	if l.checked != nil {
		if l.methodRoot == nil {
			l.methodRoot = env
		} else {
			env.ShareNominalMethods(l.methodRoot)
		}
	}
	return env
}

func (l *moduleLoader) load(importer modulePath, name string) object.Object {
	if _, standard := standardSources[modulePath(name)]; standard && l.checked == nil {
		return moduleError("standard modules require static checking (use --types or --engine=vm)")
	}
	if l.checked == nil && l.options.Source == nil {
		return moduleError("module loading is disabled")
	}
	resolved, err := l.options.resolve(importer, name)
	if err != nil {
		return moduleError("%s", err)
	}
	if cached, ok := l.ready[resolved]; ok {
		return cached
	}
	return l.initialize(resolved)
}

func (l *moduleLoader) initialize(name modulePath) object.Object {
	if l.loading[name] || name == modulePath(l.options.Entry) {
		return moduleError("cyclic module import: %s", name)
	}
	if len(l.loading) >= maxModuleDepth {
		return moduleError("module import depth exceeds %d", maxModuleDepth)
	}
	l.loading[name] = true
	defer delete(l.loading, name)
	var namespace object.Object
	if l.checked != nil {
		namespace = l.evaluateChecked(name)
	} else {
		namespace = l.evaluate(name)
	}
	switch namespace.(type) {
	case *object.HashMap, *object.Record:
		l.ready[name] = namespace
	}
	return namespace
}

func (l *moduleLoader) evaluate(name modulePath) object.Object {
	source, failure := l.options.Source.ReadText(string(name))
	if failure != "" {
		return moduleError("cannot import %s: %s", name, failure)
	}
	if err := validateModuleSource(source); err != nil {
		return err
	}
	program, _, reports := prepareModule(name, source, false)
	if len(reports) != 0 {
		// The existing evaluator carries one diagnostic; preserve the first
		// report's source and frames instead of replacing them with a string.
		report := reports[0]
		return &object.Error{Kind: report.Kind, Message: report.Message, Span: report.Span, Stack: report.Stack}
	}
	if len(program.Exports) != 0 {
		if site, found := moduleReturn(program); found {
			return &object.Error{Kind: diagnostic.Runtime, Message: "module cannot return before its declared exports", Span: site}
		}
	}
	return moduleExports(evaluator.Eval(program, l.environment(name)))
}

func validateModuleSource(source string) *object.Error {
	if len(source) > fileio.MaxTextBytes {
		return moduleError("module source exceeds size limit")
	}
	if !utf8.ValidString(source) {
		return moduleError("module source must be UTF-8")
	}
	return nil
}

func moduleExports(value object.Object) object.Object {
	switch result := value.(type) {
	case *object.Error:
		return result
	case *object.HashMap:
		if err := validateExports(result); err != nil {
			return err
		}
		return result
	default:
		return moduleError("module must return a HashMap of exports")
	}
}

func validateExports(exports *object.HashMap) *object.Error {
	for _, pair := range exports.Pairs {
		if _, ok := pair.Key.(*object.String); !ok {
			return moduleError("module export names must be strings")
		}
		if invalidExport(pair.Value) {
			return moduleError("module exports must be non-null values")
		}
	}
	return nil
}

func invalidExport(value object.Object) bool {
	return value == nil || value.Type() == object.NULL_OBJ
}

func moduleError(format string, args ...any) *object.Error {
	return &object.Error{Kind: diagnostic.Runtime, Message: fmt.Sprintf(format, args...)}
}
