// Package verify translates a conservative subset of checked Monkey functions
// into counterexample queries. It does not evaluate Monkey programs.
package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
)

type Options struct {
	Function          string
	Requires          string // optional predicate with the same parameter types
	Ensures           string // optional predicate with parameters followed by the result
	Prove             bool   // require a Bool result to be true
	MaxRecursionDepth int    // zero rejects recursion; positive bounds active frames per function
	MaxLoopIterations int    // zero rejects loops; positive bounds iterations per invocation
}

type Input struct {
	Name, Symbol string
}

// Query contains declarations and assertions, without check-sat or model commands.
type Query struct {
	SMTLIB string
	Inputs []Input
}

func (q Query) Script() string { return q.SMTLIB + "(check-sat)\n" }

type term struct {
	value, safe string
	typ         *types.Type
}

type function struct {
	unit *proofUnit
	node *ast.FunctionLiteral
	typ  *types.Type
}

type encoder struct {
	*proofUnit
	units                       []*proofUnit
	witnesses                   []checkedWitness
	declaringInputs             bool
	unpacked                    ast.Expression
	payloadType                 *types.Type
	active                      map[*ast.FunctionLiteral]int
	refinements                 map[*ast.FunctionLiteral][]*boundaryRule
	maxRecursionDepth           int
	maxLoopIterations           int
	induction                   *inductionProof
	inductiveLoop               bool
	out                         strings.Builder
	next, budget                int
	usesFloat, usesBits         bool
	tensorFunctions             bool
	textFunctions, trimFunction bool
	caseSources                 map[string]string
	knownText                   map[string]string
	knownShapes                 map[string][]int
	arrayItems                  map[string][]term
	callbackScope               *callbackScope
	arrayDecimal                bool
	iteratorPlans               map[string]iteratorPlan
	mapSupports                 map[string]*mapSupport
	mapOrderDeclared            bool
	layouts                     map[types.ID]layout
	registering                 map[types.ID]int
	pending                     []pendingLayout
	predicates                  *groupPredicates
	substitution                map[types.ID]*types.Type
	flow                        *controlOutcome
	controlResult               *types.Type
	loopTargets                 []loopTarget
}

// Build checks only the named function and its supported callees, assuming
// their declarations have been reached. Every call and arithmetic operation
// is modeled, including failures in intermediate expressions.
func Build(checked *typecheck.Result, options Options) (Query, error) {
	return BuildWithModules(checked, options, nil)
}

// BuildWithModules expands checked dependency bodies under the same
// assumption that declarations and module initialization have completed.
func BuildWithModules(checked *typecheck.Result, options Options, snapshots []typecheck.ModuleSnapshot) (Query, error) {
	e, err := newEncoder(checked, options, snapshots)
	if err != nil {
		return Query{}, err
	}
	return e.build(options)
}

func newEncoder(checked *typecheck.Result, options Options, snapshots []typecheck.ModuleSnapshot) (*encoder, error) {
	if !acceptedUnit(checked) {
		return nil, fmt.Errorf("verification requires successful static analysis")
	}
	if err := options.validate(); err != nil {
		return nil, err
	}
	e := encoder{
		proofUnit:   newProofUnit(checked),
		knownShapes: make(map[string][]int),
		arrayItems:  make(map[string][]term),
		mapSupports: make(map[string]*mapSupport),
		active:      make(map[*ast.FunctionLiteral]int), budget: 4096,
		maxRecursionDepth: options.MaxRecursionDepth,
		maxLoopIterations: options.MaxLoopIterations,
	}
	if err := e.linkModules(snapshots); err != nil {
		return nil, err
	}
	return &e, nil
}

func (options Options) validate() error {
	if options.Function == "" {
		return fmt.Errorf("a verification function is required")
	}
	if options.MaxRecursionDepth < 0 || options.MaxRecursionDepth > 32 {
		return fmt.Errorf("max recursion depth must be between 0 and 32")
	}
	if options.MaxLoopIterations < 0 || options.MaxLoopIterations > 32 {
		return fmt.Errorf("max loop iterations must be between 0 and 32")
	}
	return nil
}

func (e *encoder) build(options Options) (Query, error) {
	target, err := e.lookup(options.Function)
	if err != nil {
		return Query{}, err
	}
	args, inputs, err := e.declareInputs(target)
	if err != nil {
		return Query{}, err
	}
	pre, err := e.precondition(target, options, args)
	if err != nil {
		return Query{}, err
	}
	body, err := e.apply(target, args)
	if err != nil {
		return Query{}, err
	}
	if body.typ.Kind() == types.Iterator && len(e.iteratorPlans) != 0 {
		return Query{}, unsupported(target.node, "consume the constructed Iterator inside the verification target")
	}
	post, err := e.postcondition(target, options, args, body)
	if err != nil {
		return Query{}, err
	}
	bad := app("or", app("not", pre.safe), app("and", pre.value,
		app("not", app("and", body.safe, post.safe, post.value))))
	return e.query(bad, inputs), nil
}

func (e *encoder) logic() string {
	if e.usesFloat || e.usesBits {
		return "ALL"
	}
	if len(e.layouts) != 0 {
		return "ALL"
	}
	return "QF_NIA"
}

func (e *proofUnit) collectFunctions() {
	for _, stmt := range e.analysis.Program.Statements {
		switch decl := stmt.(type) {
		case *ast.LetStatement:
			if decl.Constant {
				e.constants[e.analysis.Declarations[decl.Name]] = decl
				continue
			}
			if decl.Mutable {
				continue
			}
			e.collectCallable(decl.Name, decl.Value)
		case *ast.MethodStatement:
			e.collectCallable(decl.Binding, decl.Function)
		case *ast.ImplStatement:
			for _, method := range decl.Methods {
				e.collectCallable(method.Binding, method.Function)
			}
		}
	}
}

func (e *proofUnit) lookup(name string) (function, error) {
	binding, ok := e.analysis.Next.Lookup(name)
	if ok {
		if fn, found := e.functions[binding.ID]; found {
			return fn, nil
		}
	}
	return function{}, fmt.Errorf("%q must name a visible top-level immutable function declaration", name)
}

func scalar(t *types.Type) bool {
	return t.Kind() == types.Boolean || types.RuntimeNumeric(t) || definedScalar(t)
}

func sortOf(t *types.Type) string {
	if definedScalar(t) {
		t = types.ScalarBase(t)
	}
	switch t.Kind() {
	case types.Boolean:
		return "Bool"
	case types.Float:
		if types.Equal(t, types.F32) {
			return "(_ FloatingPoint 8 24)"
		}
		return "(_ FloatingPoint 11 53)"
	default:
		return "Int"
	}
}

func (e *encoder) signature(fn function) error {
	if fn.typ.Kind() != types.Function ||
		len(fn.typ.Parameters()) != len(fn.node.Parameters) {
		return fmt.Errorf("only monomorphic functions are supported")
	}
	if err := e.register(fn.typ.Arguments()[0]); err != nil {
		return err
	}
	for i, param := range fn.typ.Parameters() {
		if param.ByName || fn.node.Parameters[i].Mutable {
			return fmt.Errorf("only immutable eager parameters are supported")
		}
		if err := e.register(param.Type); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) declareInputs(fn function) ([]term, []Input, error) {
	if err := e.registerInputs(fn); err != nil {
		return nil, nil, err
	}
	if err := e.signature(fn); err != nil {
		return nil, nil, err
	}
	var args []term
	var inputs []Input
	for i, param := range fn.typ.Parameters() {
		symbol := fmt.Sprintf("p%d", i)
		fmt.Fprintf(&e.out, "(declare-const %s %s)\n", symbol, e.sort(param.Type))
		valid, err := e.valid(param.Type, symbol)
		if err != nil {
			return nil, nil, err
		}
		if valid != "true" {
			fmt.Fprintf(&e.out, "(assert %s)\n", valid)
		}
		args = append(args, e.mapInput(term{symbol, "true", param.Type}))
		inputs = append(inputs, Input{fn.node.Parameters[i].Value, symbol})
	}
	return args, inputs, nil
}

func (e *encoder) precondition(target function, options Options, args []term) (term, error) {
	fn, err := e.condition(target, options, false)
	if err != nil {
		return term{}, err
	}
	if fn.node == nil {
		return term{"true", "true", types.Bool}, nil
	}
	return e.predicate(fn, args)
}

func (e *encoder) postcondition(target function, options Options, args []term, body term) (term, error) {
	result := term{"true", "true", types.Bool}
	if options.Prove {
		if !types.Equal(body.typ, types.Bool) {
			return term{}, fmt.Errorf("--prove requires a Bool result")
		}
		result.value = body.value
	}
	fn, err := e.condition(target, options, true)
	if err != nil {
		return term{}, err
	}
	if fn.node == nil {
		return result, nil
	}
	postArgs := append(append([]term(nil), args...), body)
	post, err := e.predicate(fn, postArgs)
	if err != nil {
		return term{}, err
	}
	return term{app("and", result.value, post.value), post.safe, types.Bool}, nil
}

func (e *encoder) predicate(fn function, args []term) (term, error) {
	t, err := e.apply(fn, args)
	if err == nil && !types.Equal(t.typ, types.Bool) {
		err = fmt.Errorf("contract functions must return Bool")
	}
	return t, err
}

func app(op string, args ...string) string {
	return "(" + op + " " + strings.Join(args, " ") + ")"
}

func (e *encoder) define(sort, value string) string {
	e.next++
	name := fmt.Sprintf("v%d", e.next)
	if e.callbackScope != nil {
		return e.callbackScope.bind(name, value)
	}
	fmt.Fprintf(&e.out, "(define-fun %s () %s %s)\n", name, sort, value)
	return name
}

func (e *encoder) result(typ *types.Type, value, safe string) term {
	if typ.Kind() == types.Float {
		e.usesFloat = true
	}
	out := term{e.define(e.sort(typ), value), e.define("Bool", safe), typ}
	// An exact alias (including a function result) preserves map support.
	if support := e.mapSupports[value]; support != nil {
		e.mapSupports[out.value] = support
	}
	return out
}
