// Package semantic resolves expanded syntax without executing user code.
// Its node-indexed IR is shared by future type checking and compilation.
package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

const DiagnosticKind diagnostic.Kind = "semantic"

type BindingID uint64
type FrameID uint64
type ScopeID uint64
type LoopID uint64

type BindingKind uint8

const (
	GlobalBinding BindingKind = iota
	LocalBinding
	ParameterBinding
	IterationBinding
	BuiltinBinding
	ModuleBinding
	PatternBinding
)

type ArgumentMode uint8

const (
	Eager ArgumentMode = iota
	ByName
	UnresolvedMode
)

type Binding struct {
	ID         BindingID
	Symbol     ast.Symbol
	Span       token.Span
	Kind       BindingKind
	Frame      FrameID
	Scope      ScopeID
	Slot       int
	Mutable    bool
	ByName     bool
	Recursive  bool
	MethodName string // private method closure, empty for ordinary bindings
}

type Access uint8

const (
	GlobalAccess Access = iota
	LocalAccess
	CaptureAccess
	BuiltinAccess
	ModuleAccess
)

type Use uint8

const (
	Read Use = iota
	Write
	ReadWrite
)

type Reference struct {
	Binding BindingID
	Access  Access
	Use     Use
}

type FrameKind uint8

const (
	RootFrame FrameKind = iota
	FunctionFrame
	DeferredFrame
	CandidateFrame
)

type Capture struct {
	Binding BindingID
	ByCell  bool
}

type Frame struct {
	ID       FrameID
	Parent   FrameID
	Kind     FrameKind
	Slots    int
	Captures map[BindingID]Capture
}

type ScopeKind uint8

const (
	RootScope ScopeKind = iota
	FunctionScope
	IterationScope
	MacroScope
	ArgumentScope
	MatchScope
)

type Scope struct {
	ID     ScopeID
	Parent ScopeID
	Frame  FrameID
	Kind   ScopeKind
}

type Loop struct {
	ID    LoopID
	Scope ScopeID
	Label ast.LoopLabel
}

type Argument struct {
	Mode  ArgumentMode
	Frame FrameID // zero for eager; candidate for unresolved callable modes
}

// Analysis retains the exact expanded AST and side tables. Zero IDs mean
// unresolved/absent, never a valid slot. Types and BindingTypes are filled
// by the subsequent checker, not guessed during name resolution.
type Analysis struct {
	Program                 *ast.Program
	Bindings                map[BindingID]Binding
	Declarations            map[*ast.Identifier]BindingID
	References              map[*ast.Identifier]Reference
	HoleScopes              map[*ast.HoleExpression]map[string]BindingID // definite source bindings visible at each hole
	Frames                  map[FrameID]*Frame
	Scopes                  map[ScopeID]Scope
	Functions               map[*ast.FunctionLiteral]FrameID
	FunctionGroups          map[*ast.LetStatement]int // first declaration -> contiguous run needing forward cells
	Loops                   map[ast.Statement]Loop
	Controls                map[ast.Statement]LoopID
	Calls                   map[*ast.CallExpression]Call
	CandidateBoundaryErrors map[FrameID]bool                           // argument frames that need a definite evaluation mode
	MemberBrackets          map[*ast.IndexExpression]bool              // explicit member type arguments
	TypeApplications        map[*ast.IndexExpression]bool              // chosen type application, not value index
	TypeCalls               map[*ast.CallExpression]bool               // checked type-name conversion, not a value call
	RootModuleImports       map[*ast.LetStatement]bool                 // direct immutable top-level imports activate public method signatures
	ImportedMethodCalls     map[*ast.CallExpression]types.ModuleMethod // exact external checked signature
	TypeExports             map[*ast.Identifier]bool                   // type-only entries in a synthetic module export tuple
	TypeQualifiers          map[*ast.TypeExpression]BindingID          // lexical namespace of qualified type syntax
	TypeMembers             map[*ast.FieldExpression]bool              // qualifier is a type name, not a runtime receiver
	MethodCalls             map[*ast.CallExpression]BindingID          // selected by the type checker
	ConstraintCalls         map[*ast.CallExpression]*types.Interface   // checked generic receiver calls
	ConstraintWitnesses     []ConstraintWitness                        // statically discharged type argument obligations
	Types                   map[ast.Node]*types.Type
	BindingTypes            map[BindingID]*types.Type
	Diagnostics             []diagnostic.Diagnostic
	Next                    *State // non-nil only after successful resolution
}

// ConstraintWitness records a checked instantiation. A rigid argument
// delegates to its enclosing contract; a concrete argument has exact
// implementation binding IDs for every required method.
type ConstraintWitness struct {
	Span            token.Span
	Argument        *types.Type
	Contract        *types.Interface
	Methods         map[string]BindingID
	ImportedMethods map[string]types.ModuleMethod // not local lexical IDs
}
