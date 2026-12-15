package typecheck

import (
	"slices"

	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Calls through members or stored values must agree with the checked callable and
// lexical analysis. Rebuild from the original state instead of trying to
// move declarations and captures between already resolved frames. The
// ordinary path remains one pass when all modes already agree.
func checkWithImports(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	program, reports := normalizeInherentImpls(program, previous)
	if len(reports) != 0 {
		return &Result{Diagnostics: reports}
	}
	result := checkMemberModes(program, previous, dependencies, moduleDefinition)
	if result.Next == nil || len(result.methodValues) == 0 {
		return result
	}
	// Only receiver typing distinguishes a method from an ordinary field.
	// Resolve the generated closures from the same pre-submission state.
	expanded := ast.Rewrite(program, result.expandMethodValue).(*ast.Program)
	return checkMemberModes(expanded, previous, dependencies, moduleDefinition)
}

func checkMemberModes(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	reconcile := memberModeReconciliation{
		hints:  make(map[*ast.CallExpression][]semantic.ArgumentMode),
		inputs: make(map[inputKey]*types.Type),
	}
	const maxPasses = 4
	for pass := 1; ; pass++ {
		known := len(reconcile.inputs)
		result := reconcile.checkPass(program, previous, dependencies, moduleDefinition)
		if !reconcile.retry(result) && len(reconcile.inputs) == known {
			return reconcile.verify(result)
		}
		if pass == maxPasses {
			result.Next = nil
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Kind: DiagnosticKind, Span: program.Span(),
				Message: "argument evaluation modes or input types did not stabilize; annotate the callable explicitly",
			})
			return result
		}
	}
}

type memberModeReconciliation struct {
	hints  map[*ast.CallExpression][]semantic.ArgumentMode
	inputs map[inputKey]*types.Type
}

func (r *memberModeReconciliation) retry(result *Result) bool {
	if r.learnCheckedModes(result) {
		return true
	}
	return r.tryEagerCandidates(result.Analysis)
}

func (r *memberModeReconciliation) learnCheckedModes(result *Result) bool {
	changed := false
	for call, modes := range result.CallModes {
		if memberModeTarget(call) && differentModes(result.Analysis.Calls[call], modes) {
			r.hints[call] = slices.Clone(modes)
			changed = true
		}
	}
	return changed
}

// An unresolved member's candidate frame can reject a return,
// propagation or declaration before the checker sees its receiver.
// Try the eager lexical interpretation only for those failed frames.
func (r *memberModeReconciliation) tryEagerCandidates(analysis *semantic.Analysis) bool {
	if len(analysis.CandidateBoundaryErrors) == 0 {
		return false
	}
	changed := false
	for call, info := range analysis.Calls {
		if !memberModeTarget(call) {
			continue
		}
		if modes := provisionalEagerModes(info, analysis.CandidateBoundaryErrors); modes != nil {
			r.hints[call] = modes
			changed = true
		}
	}
	return changed
}

func provisionalEagerModes(info semantic.Call, failed map[semantic.FrameID]bool) []semantic.ArgumentMode {
	modes := make([]semantic.ArgumentMode, len(info.Arguments))
	unresolved := false
	for i, arg := range info.Arguments {
		modes[i] = arg.Mode
		if failed[arg.Frame] {
			modes[i] = semantic.Eager
			unresolved = true
		}
	}
	if !unresolved {
		return nil
	}
	return modes
}

func memberModeTarget(call *ast.CallExpression) bool {
	switch target := call.Function.(type) {
	case *ast.FieldExpression, *ast.Identifier:
		return true
	case *ast.IndexExpression:
		_, ok := target.Left.(*ast.FieldExpression)
		return ok
	default:
		return false
	}
}

func differentModes(info semantic.Call, modes []semantic.ArgumentMode) bool {
	if len(info.Arguments) != len(modes) {
		return false // not a source call (or the checker rejected its arity)
	}
	for i, arg := range info.Arguments {
		if arg.Mode != modes[i] {
			return true
		}
	}
	return false
}

// A speculative lexical pass must not become an accepted analysis for a
// call whose signature was never checked (for example, a Never receiver).
func (r *memberModeReconciliation) verify(result *Result) *Result {
	if result.Next == nil {
		return result
	}
	for call, modes := range r.hints {
		if len(result.CallModes[call]) != len(modes) {
			result.Next = nil
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Kind: DiagnosticKind, Span: call.Span(),
				Message: "member argument evaluation mode could not be verified",
			})
			break
		}
	}
	return result
}
