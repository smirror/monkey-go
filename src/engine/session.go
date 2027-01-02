// Package engine provides the execution boundary shared by CLI and REPL.
// It keeps parsing and macro expansion separate from the interpreter backend.
package engine

import (
	"io"
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/fileio"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"monkey-go/src/programio"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"slices"
)

// Options supplies host capabilities. A nil Stdout discards program output.
// Args excludes the source filename and is copied when a session is created.
type Options struct {
	Trace  object.RuntimeTrace
	Stdout io.Writer
	Args   []string
	// Files is a host-owned, rooted filesystem grant. Zero denies access.
	Files fileio.Access
	// CallI64 grants checked std:host calls to this session and its imports.
	CallI64 builtin.I64Host
	// Stdin is the optional shared program input stream. Nil denies input().
	Stdin *programio.Lines
	// Modules grants module source loading independently of file I/O.
	Modules ModuleOptions
	// Typed opts in to static checking before execution. Dynamic is the
	// compatibility default during the migration.
	Typed bool
	// ExperimentalArrayStorage opts into accessor-only runtime arrays.
	// Zero preserves the historical public Elements slice contract.
	ExperimentalArrayStorage object.ArrayStorageMode
}

// Session owns persistent runtime and macro definitions. Separate sessions
// are independent. Calls to one Session must be serialized by its caller.
type Session struct {
	env          *object.Environment
	macroEnv     *object.Environment
	typedState   *typecheck.State
	typedFailure error
	modules      *moduleLoader
}

// Result contains either a language value (nil for empty input) or diagnostics.
// Values and diagnostic source snapshots remain available to the Go host.
type Result struct {
	Value       object.Object
	Diagnostics []diagnostic.Diagnostic
}

func NewSession(options Options) *Session {
	if options.Stdout == nil {
		options.Stdout = io.Discard
	}
	runtime := evaluator.RuntimeOptions{
		Trace: options.Trace, Out: options.Stdout, Args: slices.Clone(options.Args),
		Files: options.Files, Stdin: options.Stdin,
		ExperimentalArrayStorage: options.ExperimentalArrayStorage,
	}
	loader := newModuleLoader(options.Modules, runtime)
	loader.host = options.CallI64
	if options.Typed {
		loader.checked = newModuleGraph(options.Modules)
	}
	session := &Session{
		modules:  loader,
		env:      loader.environment(modulePath(options.Modules.Entry)),
		macroEnv: object.NewEnvironment(),
	}
	if options.Typed {
		session.typedState = newTypeState()
	}
	return session
}

// Execute parses, expands and evaluates source with this session's bindings.
// Like the original REPL, it does not roll back executed statements or macro
// definitions on errors. A parse error prevents any evaluation or registration.
func (s *Session) Execute(filename, source string) Result {
	if s.typedState != nil {
		return s.executeTyped(filename, source)
	}
	program, diagnostics := prepareUntyped(token.Source{Name: filename, Text: source}, s.macroEnv)
	if len(diagnostics) != 0 {
		return Result{Diagnostics: diagnostics}
	}
	value := evaluator.Eval(program, s.env)
	if err, ok := value.(*object.Error); ok {
		return Result{Diagnostics: err.Diagnostics()}
	}
	return Result{Value: value}
}

// Check parses and expands source in a fresh macro environment and rejects
// unresolved holes. It does not evaluate, check types or resolve names.
func Check(filename, source string) []diagnostic.Diagnostic {
	_, diagnostics := prepareUntyped(token.Source{Name: filename, Text: source}, object.NewEnvironment())
	return diagnostics
}

// Dynamic sessions skip type checking. Reject every source hole before
// registering macros or evaluating any part of the program.
func prepareUntyped(source token.Source, macros *object.Environment) (*ast.Program, []diagnostic.Diagnostic) {
	program, _, reports := prepare(source, macros, false)
	return program, reports
}

func prepare(source token.Source, macros *object.Environment, typed bool) (*ast.Program, []*ast.HoleExpression, []diagnostic.Diagnostic) {
	p := parser.New(lexer.NewWithFilename(source.Name, source.Text))
	program := p.ParseProgram()
	if diagnostics := p.Diagnostics(); len(diagnostics) != 0 {
		return nil, nil, diagnostics
	}
	holes := p.Holes()
	if !typed && len(holes) > 0 {
		return nil, nil, holeDiagnostics(holes, nil)
	}
	evaluator.DefineMacros(program, macros)
	expanded, err := evaluator.ExpandMacros(program, macros)
	if err != nil {
		return nil, nil, []diagnostic.Diagnostic{macroDiagnostic(err)}
	}
	return expanded.(*ast.Program), holes, nil
}

// Macro expansion can discard an unused template or argument. Only add a
// generic report for source sites the checker did not already diagnose.
func rejectUnreportedHoles(checked *typecheck.Result, holes []*ast.HoleExpression) {
	if len(holes) != 0 {
		checked.Next = nil
		checked.Diagnostics = append(checked.Diagnostics, holeDiagnostics(holes, checked.Holes)...)
	}
}

func holeDiagnostics(holes []*ast.HoleExpression, typed []typecheck.TypedHole) []diagnostic.Diagnostic {
	reported := make(map[token.Span]bool, len(typed))
	for _, h := range typed {
		reported[h.Span] = true
	}
	var reports []diagnostic.Diagnostic
	for _, hole := range holes {
		if !reported[hole.Span()] {
			reports = append(reports, diagnostic.Diagnostic{
				Kind: typecheck.DiagnosticKind, Span: hole.Span(),
				Message: "unresolved typed hole " + hole.String(),
			})
		}
	}
	return reports
}

func macroDiagnostic(err error) diagnostic.Diagnostic {
	if located, ok := err.(*evaluator.MacroExpansionError); ok {
		return located.Diagnostic()
	}
	return diagnostic.Diagnostic{Kind: diagnostic.Macro, Message: err.Error()}
}
