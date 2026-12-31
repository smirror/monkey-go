// Package typecheck performs static analysis of expanded Monkey programs.
// It does not evaluate source or invoke host capabilities.
package typecheck

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

const DiagnosticKind diagnostic.Kind = "type"

// State owns both lexical and type identities for accepted submissions.
type State struct {
	names         *semantic.State
	bindings      map[semantic.BindingID]*types.Type
	schemes       map[semantic.BindingID]scheme
	declaredTypes map[string]*types.Type
	genericTypes  map[string]*types.Nominal
	constants     map[semantic.BindingID]ast.Expression
	ownedNominals map[types.ID]bool
	moduleImports map[types.ID]*types.Type
	methods       map[methodKey]semantic.BindingID
	associated    map[methodKey]semantic.BindingID
	interfaces    map[string]*types.Interface
	impls         map[implKey]implementation
}

func NewState(options semantic.Options) *State {
	return &State{
		names:         semantic.NewState(options),
		bindings:      make(map[semantic.BindingID]*types.Type),
		schemes:       make(map[semantic.BindingID]scheme),
		declaredTypes: make(map[string]*types.Type),
		genericTypes:  make(map[string]*types.Nominal),
		constants:     make(map[semantic.BindingID]ast.Expression),
		ownedNominals: make(map[types.ID]bool),
		moduleImports: make(map[types.ID]*types.Type),
		methods:       make(map[methodKey]semantic.BindingID),
		associated:    make(map[methodKey]semantic.BindingID),
		interfaces:    make(map[string]*types.Interface),
		impls:         make(map[implKey]implementation),
	}
}

func (s *State) Lookup(name string) (*types.Type, bool) {
	binding, ok := s.names.Lookup(name)
	if !ok {
		return nil, false
	}
	typ, ok := s.bindings[binding.ID]
	return typ, ok
}

type Result struct {
	Analysis            *semantic.Analysis
	Imports             map[*ast.CallExpression]*types.Type // resolved static imports, including forward references
	Type                *types.Type
	Diagnostics         []diagnostic.Diagnostic
	Holes               []TypedHole             // in source order, even though an incomplete program has no Next
	Warnings            []diagnostic.Diagnostic // Non-fatal, separate from the execution gate.
	Operations          map[*ast.InfixExpression]types.Operation
	CallModes           map[*ast.CallExpression][]semantic.ArgumentMode
	Quantified          map[semantic.BindingID][]types.ID
	Next                *State
	constants           map[semantic.BindingID]ast.Expression
	functionTemplates   map[*ast.FunctionLiteral]*types.Type
	specializedValues   map[ast.Expression]*types.Type
	polymorphicSources  map[ast.Expression]*types.Type
	callSignatures      map[*ast.CallExpression]*types.Type
	methodValues        map[*ast.FieldExpression]*types.Type // checked signature without self
	numericParseValues  map[*ast.FieldExpression]*types.Type
	associatedLayouts   map[*ast.FieldExpression]*types.Type
	associatedValues    map[*ast.FieldExpression]semantic.BindingID
	importedAssociated  map[*ast.FieldExpression]types.ID
	associatedOwners    map[*ast.LetStatement]types.ID
	tensorZerosTargets  map[*ast.CallExpression]*types.Type
	tensorNarrowTargets map[*ast.CallExpression]*types.Type
	dynamicCoercions    map[ast.Expression]dynamicCoercion
}

type checker struct {
	deferDiscards      []*ast.ExpressionStatement
	usedNoneBindings   map[semantic.BindingID]bool
	methodBounds       map[*ast.TypeExpression]methodBound
	imports            ImportResolver
	importedConstant   AssociatedConstantResolver
	moduleDefinition   bool
	ownedNominals      map[types.ID]bool
	moduleImports      map[types.ID]*types.Type
	typeNames          map[string]*types.Type
	declaredTypes      map[string]*types.Type
	genericTypes       map[string]*types.Nominal
	runtimeLayouts     []runtimeLayout
	activeRigids       map[types.ID]bool
	activeGenericCalls map[semantic.BindingID]scheme
	result             *Result
	bindings           map[semantic.BindingID]*types.Type
	schemes            map[semantic.BindingID]scheme
	nodes              map[ast.Node]*types.Type
	order              []ast.Node
	solver             types.Solver
	pendingOperators   []pendingOperator
	holes              map[*ast.HoleExpression]TypedHole
	returnUses         *returnUses
	exitHints          recursiveExitHints
	inputShapes        map[inputKey]*types.Type
	requiredShapes     map[types.ID]bool
	generalized        map[types.ID]bool
	flow               flowFacts
	constants          map[semantic.BindingID]ast.Expression
	methods            map[methodKey]semantic.BindingID
	associated         map[methodKey]semantic.BindingID
	interfaces         map[string]*types.Interface
	obligations        []constraintObligation
	impls              map[implKey]implementation
}

type returns struct {
	deferBody bool
	contract  bool
	expected  *types.Type
	values    []*types.Type
}

// Check resolves and checks a successfully parsed, macro-expanded program.
// A failed submission cannot mutate the prior lexical or type state.
func Check(program *ast.Program, previous *State) *Result {
	return CheckWithImports(program, previous, nil)
}

// CheckWithImports resolves statically known import dependencies through an
// explicitly supplied source-analysis capability, never by evaluating code.
func CheckWithImports(program *ast.Program, previous *State, imports ImportResolver) *Result {
	return CheckWithDependencies(program, previous, ModuleDependencies{Import: imports})
}

// CheckModule checks a separate module definition. Only its own nominal
// types may acquire methods/impls; entry programs retain local extensions.
func CheckModule(program *ast.Program, previous *State, imports ImportResolver) *Result {
	return CheckModuleWithDependencies(program, previous, ModuleDependencies{Import: imports})
}

// CheckWithDependencies extends static imports with immutable constant snapshots.
func CheckWithDependencies(program *ast.Program, previous *State, dependencies ModuleDependencies) *Result {
	return checkWithImports(program, previous, dependencies, false)
}

func CheckModuleWithDependencies(program *ast.Program, previous *State, dependencies ModuleDependencies) *Result {
	return checkWithImports(program, previous, dependencies, true)
}

func (r *memberModeReconciliation) checkPass(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	if previous == nil || previous.names == nil {
		previous = NewState(semantic.Options{})
	}
	analysis := semantic.ResolveWithCallModes(program, previous.names, r.hints)
	result := &Result{
		Analysis: analysis, Diagnostics: slices.Clone(analysis.Diagnostics),
		Operations:          make(map[*ast.InfixExpression]types.Operation),
		CallModes:           make(map[*ast.CallExpression][]semantic.ArgumentMode),
		Quantified:          make(map[semantic.BindingID][]types.ID),
		functionTemplates:   make(map[*ast.FunctionLiteral]*types.Type),
		specializedValues:   make(map[ast.Expression]*types.Type),
		polymorphicSources:  make(map[ast.Expression]*types.Type),
		callSignatures:      make(map[*ast.CallExpression]*types.Type),
		numericParseValues:  make(map[*ast.FieldExpression]*types.Type),
		associatedLayouts:   make(map[*ast.FieldExpression]*types.Type),
		associatedValues:    make(map[*ast.FieldExpression]semantic.BindingID),
		importedAssociated:  make(map[*ast.FieldExpression]types.ID),
		associatedOwners:    make(map[*ast.LetStatement]types.ID),
		tensorZerosTargets:  make(map[*ast.CallExpression]*types.Type),
		tensorNarrowTargets: make(map[*ast.CallExpression]*types.Type),
		dynamicCoercions:    make(map[ast.Expression]dynamicCoercion),
	}
	if len(result.Diagnostics) != 0 {
		return result
	}
	c := &checker{
		inputShapes: r.inputs, methodBounds: r.methodBounds, exitHints: r.exits,
		imports: dependencies.Import, importedConstant: dependencies.AssociatedConstant, moduleDefinition: moduleDefinition,
		ownedNominals: cloneOrMake(previous.ownedNominals),
		moduleImports: cloneOrMake(previous.moduleImports),
		result:        result, bindings: maps.Clone(previous.bindings), schemes: maps.Clone(previous.schemes),
		nodes: make(map[ast.Node]*types.Type), generalized: make(map[types.ID]bool),
		flow: make(flowFacts), declaredTypes: cloneOrMake(previous.declaredTypes),
		genericTypes: cloneOrMake(previous.genericTypes),
		constants:    cloneOrMake(previous.constants),
		methods:      cloneOrMake(previous.methods),
		associated:   cloneOrMake(previous.associated),
		interfaces:   cloneOrMake(previous.interfaces),
		impls:        cloneOrMake(previous.impls),
	}
	for id, scheme := range c.schemes {
		c.rememberScheme(id, scheme)
	}
	ret := &returns{}
	normal := c.statements(program.Statements, ret)
	result.Type = c.join(append(ret.values, normal)...)
	c.finishOperators()
	c.reportHoles()
	c.finish()
	r.exits.found = c.exitHints.found
	if !maps.Equal(r.exits.known, r.exits.found) {
		// A provisional pass supplies expression sites, not published types or
		// inferred parameter shapes from unreachable alternatives.
		return result
	}
	if len(result.Diagnostics) == 0 {
		c.commit()
	} else {
		c.learnShapes()
	}
	return result
}

func (c *checker) errorAt(span token.Span, format string, args ...any) {
	c.result.Diagnostics = append(c.result.Diagnostics, diagnostic.Diagnostic{
		Kind: DiagnosticKind, Message: fmt.Sprintf(format, args...), Span: span,
	})
}

func (c *checker) note(node ast.Node, typ *types.Type) *types.Type {
	if _, exists := c.nodes[node]; !exists {
		c.order = append(c.order, node)
	}
	c.nodes[node] = typ
	return typ
}

func (c *checker) binding(id *ast.Identifier) semantic.BindingID {
	return c.result.Analysis.Declarations[id]
}

func (c *checker) bind(name *ast.Identifier, typ *types.Type) {
	c.checkRigidScope(typ, name.Span())
	c.bindings[c.binding(name)] = typ
	c.note(name, typ)
}

func (c *checker) read(name *ast.Identifier) *types.Type {
	id := c.result.Analysis.References[name].Binding
	if narrowed := c.flow[id]; narrowed != nil {
		return narrowed
	}
	typ, known := c.bindings[id]
	if !known {
		c.errorAt(name.Span(), "no static type for %s", name.Value)
	}
	return c.solver.Resolve(typ)
}

func (c *checker) finish() {
	if len(c.result.Diagnostics) != 0 {
		return
	}
	if !c.checkObligations() || !c.checkRuntimeLayouts() {
		return
	}
	for _, node := range c.order {
		resolved := c.solver.Resolve(c.nodes[node])
		if c.hasUnbound(resolved) {
			c.errorAt(node.Span(), "cannot infer type; %s", inferenceHint(resolved))
			return
		}
		if !validHashKeys(resolved) {
			c.errorAt(node.Span(), "HashMap key type must be hashable")
			return
		}
		c.nodes[node] = resolved
	}
	c.checkDeferDiscards()
	for id, typ := range c.bindings {
		c.bindings[id] = c.solver.Resolve(typ)
	}
	for id, scheme := range c.schemes {
		scheme.typ = c.solver.Resolve(scheme.typ)
		c.schemes[id] = scheme
	}
	for fn, typ := range c.result.functionTemplates {
		c.result.functionTemplates[fn] = c.solver.Resolve(typ)
	}
	for expr, typ := range c.result.polymorphicSources {
		c.result.polymorphicSources[expr] = c.solver.Resolve(typ)
	}
	for expr, typ := range c.result.specializedValues {
		c.result.specializedValues[expr] = c.solver.Resolve(typ)
	}
	for call, typ := range c.result.callSignatures {
		c.result.callSignatures[call] = c.solver.Resolve(typ)
	}
	for call, typ := range c.result.tensorNarrowTargets {
		c.result.tensorNarrowTargets[call] = c.solver.Resolve(typ)
	}
	for expr, coercion := range c.result.dynamicCoercions {
		coercion.source = c.solver.Resolve(coercion.source)
		coercion.target = c.solver.Resolve(coercion.target)
		c.result.dynamicCoercions[expr] = coercion
	}
	c.result.Type = c.solver.Resolve(c.result.Type)
}

func (c *checker) commit() {
	analysis := c.result.Analysis
	analysis.Types = c.nodes
	analysis.BindingTypes = c.bindings
	next := &State{
		names: analysis.Next, bindings: maps.Clone(c.bindings), schemes: maps.Clone(c.schemes),
		declaredTypes: maps.Clone(c.declaredTypes),
		genericTypes:  maps.Clone(c.genericTypes),
		constants:     maps.Clone(c.constants),
		ownedNominals: maps.Clone(c.ownedNominals),
		moduleImports: maps.Clone(c.moduleImports),
		methods:       maps.Clone(c.methods),
		associated:    maps.Clone(c.associated),
		interfaces:    maps.Clone(c.interfaces),
		impls:         maps.Clone(c.impls),
	}
	maps.DeleteFunc(next.bindings, func(id semantic.BindingID, _ *types.Type) bool {
		binding := analysis.Bindings[id]
		scope := analysis.Scopes[binding.Scope]
		return scope.Kind != semantic.RootScope || binding.Scope == 0
	})
	maps.DeleteFunc(next.schemes, func(id semantic.BindingID, _ scheme) bool {
		_, ok := next.bindings[id]
		return !ok
	})
	maps.DeleteFunc(next.constants, func(id semantic.BindingID, _ ast.Expression) bool {
		_, ok := next.bindings[id]
		return !ok
	})
	c.result.constants = c.constants
	c.result.Next = next
}

func (c *checker) join(values ...*types.Type) *types.Type {
	resolved := make([]*types.Type, 0, len(values))
	for _, value := range values {
		if value != nil {
			resolved = append(resolved, c.solver.Resolve(value))
		}
	}
	if len(resolved) == 0 {
		return nil
	}
	result, _ := types.Join(resolved...)
	return result
}

func construct(kind types.Kind, args ...*types.Type) *types.Type {
	result, _ := types.Apply(kind, args...)
	return result
}

func functionType(params []types.Parameter, result *types.Type) *types.Type {
	fn, _ := types.Callable(params, result)
	return fn
}

// PolymorphicSource retains a quantified result before contextual instantiation.
func (r *Result) PolymorphicSource(expr ast.Expression) *types.Type {
	if !canLower(r) {
		return nil
	}
	return r.polymorphicSources[expr]
}

// FunctionTemplate preserves the binders of a generic literal even when
// its context selects a monomorphic function at the same source location.
func (r *Result) FunctionTemplate(fn *ast.FunctionLiteral) *types.Type {
	if !canLower(r) {
		return nil
	}
	return r.functionTemplates[fn]
}

// CallSignature returns the checked full callable signature, including an
// explicit receiver for user methods and interface calls.
func (r *Result) CallSignature(node *ast.CallExpression) *types.Type {
	if !canLower(r) {
		return nil
	}
	return r.Analysis.Calls[node].Signature
}

// AssociatedLayout identifies an owner selected independently of a callable signature.
func (r *Result) AssociatedLayout(site ast.Node) *types.Type {
	if !canLower(r) {
		return nil
	}
	field, _ := site.(*ast.FieldExpression)
	return r.associatedLayouts[field]
}

// AssociatedReference exposes exact checked identities without resolving a
// name again at runtime. A nonempty owner denotes an imported member.
func (r *Result) AssociatedReference(field *ast.FieldExpression) (semantic.BindingID, types.ID) {
	if !canLower(r) {
		return 0, ""
	}
	return r.associatedValues[field], r.importedAssociated[field]
}

// AssociatedBinding reports the local lexical declaration of a public
// member in a checked defining unit.
func (s *State) AssociatedBinding(owner types.ID, name string) semantic.BindingID {
	return s.associated[methodKey{owner, name}]
}
