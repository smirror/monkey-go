package typecheck

import (
	"maps"
	"slices"

	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Checked call modes must agree with lexical analysis, including for
// methods stored in values. Rebuild from the original state instead of trying to
// move declarations and captures between already resolved frames. The
// ordinary path remains one pass when all modes already agree.
func checkWithImports(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	result := checkExpanded(program, previous, dependencies, moduleDefinition)
	if result.Next != nil {
		result.normalizeCalls()
	}
	return result
}

func checkExpanded(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	program, reports := normalizeInherentImpls(program, previous)
	if len(reports) != 0 {
		return &Result{Diagnostics: reports}
	}
	result := (memberModeReconciliation{}).check(program, previous, dependencies, moduleDefinition)
	if result.Next == nil || len(result.methodValues) == 0 {
		return result
	}
	// Only receiver typing distinguishes a method from an ordinary field.
	// Resolve the generated closures from the same pre-submission state.
	expansion := methodExpansion{values: result.methodValues, bounds: make(map[*ast.TypeExpression]methodBound)}
	expanded := ast.Rewrite(program, expansion.rewrite).(*ast.Program)
	recheck := memberModeReconciliation{methodBounds: expansion.bounds}
	return recheck.check(expanded, previous, dependencies, moduleDefinition)
}

func (reconcile memberModeReconciliation) check(program *ast.Program, previous *State, dependencies ModuleDependencies, moduleDefinition bool) *Result {
	reconcile.hints = make(map[*ast.CallExpression][]semantic.ArgumentMode)
	reconcile.inputs = make(map[inputKey]*types.Type)
	const maxPasses = 4
	for pass := 1; ; pass++ {
		known := len(reconcile.inputs)
		reconcile.exits.found = nil
		result := reconcile.checkPass(program, previous, dependencies, moduleDefinition)
		stable := maps.Equal(reconcile.exits.known, reconcile.exits.found)
		if !reconcile.retry(result) && len(reconcile.inputs) == known && stable {
			return reconcile.verify(result)
		}
		reconcile.exits.known = reconcile.exits.found
		if pass == maxPasses {
			result.Next = nil
			message := "argument evaluation modes or input types did not stabilize; annotate the callable explicitly"
			if !stable {
				message = "recursive return paths did not stabilize; annotate the return explicitly"
			}
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Kind: DiagnosticKind, Span: program.Span(),
				Message: message,
			})
			return result
		}
	}
}

type memberModeReconciliation struct {
	exits        recursiveExitHints
	methodBounds map[*ast.TypeExpression]methodBound
	hints        map[*ast.CallExpression][]semantic.ArgumentMode
	inputs       map[inputKey]*types.Type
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
		if differentModes(result.Analysis.Calls[call], modes) {
			r.hints[call] = slices.Clone(modes)
			changed = true
		}
	}
	return changed
}

// An unresolved call's candidate frame can reject a return,
// propagation or declaration before the checker sees its signature.
// Try the eager lexical interpretation only for those failed frames.
func (r *memberModeReconciliation) tryEagerCandidates(analysis *semantic.Analysis) bool {
	if len(analysis.CandidateBoundaryErrors) == 0 {
		return false
	}
	changed := false
	for call, info := range analysis.Calls {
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
				Message: "argument evaluation mode could not be verified",
			})
			break
		}
	}
	return result
}
