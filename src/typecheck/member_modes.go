package typecheck

import (
	"slices"
	"strings"

	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
)

// Member call modes must agree with both the checked callable and the
// lexical analysis. Rebuild from the original state instead of trying to
// move declarations and captures between already resolved frames. The
// ordinary path remains one pass when all modes already agree.
func checkWithImports(program *ast.Program, previous *State, imports ImportResolver, moduleDefinition bool) *Result {
	reconcile := memberModeReconciliation{hints: make(map[*ast.CallExpression][]semantic.ArgumentMode)}
	const maxPasses = 4
	for pass := 1; ; pass++ {
		result := checkMemberPass(program, previous, imports, moduleDefinition, reconcile.hints)
		if !reconcile.retry(result) {
			return result
		}
		if pass == maxPasses {
			result.Next = nil
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Kind: DiagnosticKind, Span: program.Span(),
				Message: "member argument evaluation modes did not stabilize; bind the callable explicitly",
			})
			return result
		}
	}
}

type memberModeReconciliation struct {
	hints      map[*ast.CallExpression][]semantic.ArgumentMode
	triedEager bool
}

func (r *memberModeReconciliation) retry(result *Result) bool {
	if r.learnCheckedModes(result) {
		return true
	}
	if r.triedEager || !candidateBoundaryError(result.Analysis.Diagnostics) {
		return false
	}
	r.triedEager = true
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
// Try the eager lexical interpretation for such candidates once.
func (r *memberModeReconciliation) tryEagerCandidates(analysis *semantic.Analysis) bool {
	changed := false
	for call, info := range analysis.Calls {
		if !memberModeTarget(call) || r.hints[call] != nil {
			continue
		}
		if modes := provisionalEagerModes(info); modes != nil {
			r.hints[call] = modes
			changed = true
		}
	}
	return changed
}

func provisionalEagerModes(info semantic.Call) []semantic.ArgumentMode {
	modes := make([]semantic.ArgumentMode, len(info.Arguments))
	unresolved := false
	for i, arg := range info.Arguments {
		modes[i] = arg.Mode
		if arg.Mode == semantic.UnresolvedMode {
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
	case *ast.FieldExpression:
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

func candidateBoundaryError(reports []diagnostic.Diagnostic) bool {
	for _, report := range reports {
		if strings.Contains(report.Message, "requires a resolved evaluation mode") ||
			strings.Contains(report.Message, "deferred or unresolved arguments") ||
			strings.Contains(report.Message, "loop control target is outside") {
			return true
		}
	}
	return false
}
