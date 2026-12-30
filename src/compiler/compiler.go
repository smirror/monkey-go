// Package compiler lowers accepted semantic/type analysis to bytecode.
// It does not parse, resolve names, infer types, or evaluate Monkey source.
package compiler

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

const DiagnosticKind diagnostic.Kind = "compile"

type compiler struct {
	checked          *typecheck.Result
	unpacked         ast.Expression
	unpackedType     *types.Type
	instructions     []bytecode.Instruction
	program          bytecode.Program
	slots            map[semantic.BindingID]uint32
	loops            map[semantic.LoopID]*compiledLoop
	nextLoop         uint32
	deferDepth       int
	deferredCall     *ast.CallExpression
	frame            semantic.FrameID
	queued           []queuedFunction
	queuedStart      int
	witnesses        []semantic.ConstraintWitness
	moduleID         types.ID
	modules          map[types.ID]*compiledModule
	moduleWitnesses  []moduleWitness
	entrySlots       map[semantic.BindingID]uint32
	entryMethods     map[semantic.BindingID]uint32
	entryTemplates   map[semantic.BindingID]genericTemplate
	substitution     map[types.ID]*types.Type
	genericTemplates map[semantic.BindingID]genericTemplate
	methodSlots      map[semantic.BindingID]uint32
	instances        map[genericInstance]uint32
	available        []genericTemplate
	demands          []genericDemand
	failure          *diagnostic.Diagnostic
}

func Compile(checked *typecheck.Result) (*bytecode.Program, []diagnostic.Diagnostic) {
	if !acceptedAnalysis(checked) {
		return nil, []diagnostic.Diagnostic{{Kind: DiagnosticKind, Message: "compilation requires successful type analysis"}}
	}
	c := compiler{checked: checked, slots: make(map[semantic.BindingID]uint32), witnesses: checked.Analysis.ConstraintWitnesses}
	c.program.Version = bytecode.Version
	// Avoid the first slice growths without reserving a full span for every type-only node.
	n := min(len(checked.Analysis.Types)+1, 8)
	c.instructions = make([]bytecode.Instruction, 0, n)
	c.program.Spans = make([]token.Span, 0, n)
	return c.compileSubmission()
}

func (c *compiler) compileSubmission() (*bytecode.Program, []diagnostic.Diagnostic) {
	c.statements(c.checked.Analysis.Program.Statements)
	c.compileQueued()
	c.emit(bytecode.Halt, 0, c.checked.Analysis.Program.Span())
	if c.failure != nil {
		return nil, []diagnostic.Diagnostic{*c.failure}
	}
	return c.finish()
}

func acceptedAnalysis(checked *typecheck.Result) bool {
	if checked == nil || checked.Next == nil {
		return false
	}
	return len(checked.Diagnostics) == 0 && checked.Analysis != nil && checked.Analysis.Program != nil
}

func (c *compiler) finish() (*bytecode.Program, []diagnostic.Diagnostic) {
	encoded, err := bytecode.Encode(c.instructions)
	if err == nil {
		c.program.Code = encoded
		err = c.program.Validate()
	}
	if err != nil {
		return nil, []diagnostic.Diagnostic{{Kind: DiagnosticKind, Message: err.Error()}}
	}
	return &c.program, nil
}

func (c *compiler) emit(op bytecode.Opcode, arg uint32, span token.Span) int {
	index := len(c.instructions)
	c.instructions = append(c.instructions, bytecode.Instruction{Op: op, Arg: arg})
	c.program.Spans = append(c.program.Spans, span)
	return index
}

// Only the inline block runs inside this expansion. Function and thunk
// bodies are compiled later and carry their own call sites.
func (c *compiler) macroExpansion(n *ast.MacroExpansion) {
	if n.Call == nil || n.Call.Function == nil {
		c.fail(n, "missing macro call site")
		return
	}
	index := len(c.program.MacroSites)
	c.program.MacroSites = append(c.program.MacroSites, bytecode.MacroSite{
		Start: len(c.instructions),
		Frame: diagnostic.Frame{Name: n.Call.Function.String(), Span: n.Call.Span()},
	})
	c.block(n.Body)
	c.program.MacroSites[index].End = len(c.instructions)
}

func (c *compiler) patch(index int) {
	c.instructions[index].Arg = uint32(len(c.instructions))
}

func (c *compiler) constant(value bytecode.Literal, span token.Span) {
	index := uint32(len(c.program.Constants))
	c.program.Constants = append(c.program.Constants, value)
	c.emit(bytecode.Constant, index, span)
}

func (c *compiler) fail(node ast.Node, format string, args ...any) {
	if c.failure == nil {
		c.failure = &diagnostic.Diagnostic{Kind: DiagnosticKind, Message: fmt.Sprintf(format, args...), Span: node.Span()}
	}
}

func (c *compiler) typeTarget(target *types.Type) uint32 {
	for i, t := range c.program.TypeTargets {
		if types.Equal(t, target) {
			return uint32(i)
		}
	}
	i := uint32(len(c.program.TypeTargets))
	c.program.TypeTargets = append(c.program.TypeTargets, target)
	return i
}
