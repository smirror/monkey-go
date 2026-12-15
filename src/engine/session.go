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
	"monkey-go/src/typecheck"
	"slices"
)

// Options supplies host capabilities. A nil Stdout discards program output.
// Args excludes the source filename and is copied when a session is created.
type Options struct {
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
	modules *moduleLoader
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
		Out: options.Stdout, Args: slices.Clone(options.Args),
		Files: options.Files, Stdin: options.Stdin,
		ExperimentalArrayStorage: options.ExperimentalArrayStorage,
	}
	loader := newModuleLoader(options.Modules, runtime)
	loader.host = options.CallI64
	if options.Typed {loader.checked=newModuleGraph(options.Modules)}
	session := &Session{
		modules: loader,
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
	program, diagnostics := prepare(filename, source, s.macroEnv)
	if len(diagnostics) != 0 {
		return Result{Diagnostics: diagnostics}
	}
	value := evaluator.Eval(program, s.env)
	if err, ok := value.(*object.Error); ok {
		return Result{Diagnostics: []diagnostic.Diagnostic{err.Diagnostic()}}
	}
	return Result{Value: value}
}

// Check parses and expands source in a fresh macro environment, without
// evaluating it. It does not perform static type or runtime name checking.
func Check(filename, source string) []diagnostic.Diagnostic {
	_, diagnostics := prepare(filename, source, object.NewEnvironment())
	return diagnostics
}

func prepare(filename, source string, macros *object.Environment) (ast.Node, []diagnostic.Diagnostic) {
	p := parser.New(lexer.NewWithFilename(filename, source))
	program := p.ParseProgram()
	if diagnostics := p.Diagnostics(); len(diagnostics) != 0 {
		return nil, diagnostics
	}
	evaluator.DefineMacros(program, macros)
	expanded, err := evaluator.ExpandMacros(program, macros)
	if err != nil {
		return nil, []diagnostic.Diagnostic{macroDiagnostic(err)}
	}
	return expanded, nil
}

func macroDiagnostic(err error) diagnostic.Diagnostic {
	if located, ok := err.(*evaluator.MacroExpansionError); ok {
		return located.Diagnostic()
	}
	return diagnostic.Diagnostic{Kind: diagnostic.Macro, Message: err.Error()}
}
