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
	hints := make(map[*ast.CallExpression][]semantic.ArgumentMode)
	triedEager := false
	const maxPasses = 4
	for pass := 0; ; pass++ {
		result := checkMemberPass(program, previous, imports, moduleDefinition, hints)
		changed := false
		for call, modes := range result.CallModes {
			if !memberModeTarget(call) || !differentModes(result.Analysis.Calls[call], modes) {
				continue
			}
			hints[call] = slices.Clone(modes)
			changed = true
		}
		// An unresolved member's candidate frame can reject a return,
		// propagation or declaration before the checker sees its receiver.
		// Try the eager lexical interpretation for such candidates once.
		// It is never accepted unless the actual checked modes agree.
		if !changed && !triedEager && candidateBoundaryError(result.Analysis.Diagnostics) {
			for call, info := range result.Analysis.Calls {
				if !memberModeTarget(call) || hints[call] != nil {
					continue
				}
				modes := make([]semantic.ArgumentMode, len(info.Arguments))
				unresolved := false
				for i, arg := range info.Arguments {
					modes[i] = arg.Mode
					if arg.Mode == semantic.UnresolvedMode {
						modes[i] = semantic.Eager
						unresolved = true
					}
				}
				if unresolved {
					hints[call] = modes
					changed = true
				}
			}
			triedEager = true
		}
		if !changed {
			return result
		}
		if pass+1 >= maxPasses {
			result.Next = nil
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Kind: DiagnosticKind, Span: program.Span(),
				Message: "member argument evaluation modes did not stabilize; bind the callable explicitly",
			})
			return result
		}
	}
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
