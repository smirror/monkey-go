package semantic

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"slices"
)

// BracketAlternatives keeps the diagnostics and captures of the two
// parses separate until receiver typing selects one. The ambiguous
// coordinates may contain shorthand such as [T] or T?, but may not
// introduce bindings, frames or writes during speculative resolution.
type BracketAlternatives struct {
	TypeDiagnostics  []diagnostic.Diagnostic
	ValueDiagnostics []diagnostic.Diagnostic
	valueCaptures    map[FrameID]map[BindingID]Capture
	valueBoundary    FrameID
}

// SelectValue commits only the effects of the chosen value index.
func (a *BracketAlternatives) SelectValue(analysis *Analysis) []diagnostic.Diagnostic {
	if a.valueBoundary != 0 {
		analysis.CandidateBoundaryErrors[a.valueBoundary] = true
	}
	if len(a.ValueDiagnostics) == 0 {
		a.InstallValueCaptures(analysis)
	}
	return a.ValueDiagnostics
}

func (a *BracketAlternatives) InstallValueCaptures(analysis *Analysis) {
	for frame, captures := range a.valueCaptures {
		maps.Copy(analysis.Frames[frame].Captures, captures)
	}
}

// The parser tries type syntax only before a call/member. A bare-name
// target has the existing lexical resolution rules. A field's type is
// not known until checking, so keep its two coordinate interpretations.
func (r *resolver) memberBracket(index *ast.IndexExpression, ctx context) bool {
	if _, ok := index.Left.(*ast.FieldExpression); !ok || len(index.TypeArguments) == 0 {
		return false
	}
	if !readOnlyCoordinates(index.Indices()) {
		// Macro substitution can turn a candidate into arbitrary runtime
		// syntax. Such coordinates retain ordinary value-index semantics.
		return false
	}
	r.expression(index.Left, ctx)
	r.captureMethodCandidates(index.Left.(*ast.FieldExpression).Name.Literal, ctx)
	r.bracketAlternatives(index, ctx)
	return true
}

func (r *resolver) bracketAlternatives(index *ast.IndexExpression, ctx context) {
	alternatives := &BracketAlternatives{}
	start := len(r.result.Diagnostics)
	for _, arg := range index.TypeArguments {
		r.typeSyntax(arg, ctx)
	}
	alternatives.TypeDiagnostics = slices.Clone(r.result.Diagnostics[start:])
	r.result.Diagnostics = r.result.Diagnostics[:start]
	if index.Index == nil {
		r.errorAt(index.Span(), "type-only arguments require a generic call or declared type member")
	} else {
		previous := r.bracketCaptures
		r.bracketCaptures = make(map[FrameID]map[BindingID]Capture)
		// A postfix ? may instead be an Option type suffix. Retry a
		// candidate frame only when the checker selects the value parse.
		frame := ctx.scope.info.Frame
		hadBoundary := r.result.CandidateBoundaryErrors[frame]
		r.subscriptCoordinates(index.Indices(), ctx)
		if !hadBoundary && r.result.CandidateBoundaryErrors[frame] {
			alternatives.valueBoundary = frame
			delete(r.result.CandidateBoundaryErrors, frame)
		}
		alternatives.valueCaptures = r.bracketCaptures
		r.bracketCaptures = previous
	}
	alternatives.ValueDiagnostics = slices.Clone(r.result.Diagnostics[start:])
	r.result.Diagnostics = r.result.Diagnostics[:start]
	r.result.MemberBrackets[index] = alternatives
}

func ambiguousBindingCall(index *ast.IndexExpression) bool {
	_, ok := index.Left.(*ast.Identifier)
	return ok && readOnlyCoordinates(index.Indices())
}

func readOnlyCoordinates(coords []ast.Expression) bool {
	for _, expr := range coords {
		if !readOnlyCoordinate(expr) {
			return false
		}
	}
	return true
}

func readOnlyCoordinate(expr ast.Expression) bool {
	switch node := expr.(type) {
	case *ast.Identifier, *ast.UnitLiteral, *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral, *ast.StringLiteral, *ast.Boolean:
		return true
	case *ast.InfixExpression:
		return node.Operator == token.PIPE && readOnlyCoordinate(node.Left) && readOnlyCoordinate(node.Right)
	case *ast.FieldExpression:
		return readOnlyCoordinate(node.Left)
	case *ast.IndexExpression:
		return len(node.TypeArguments) == 0 && readOnlyCoordinate(node.Left) && readOnlyCoordinates(node.Indices())
	case *ast.ArrayLiteral:
		return readOnlyCoordinates(node.Elements)
	case *ast.MatrixLiteral:
		return readOnlyCoordinates(node.Elements)
	case *ast.TupleLiteral:
		return !node.ModuleExports && readOnlyCoordinates(node.Elements)
	case *ast.HashMapLiteral:
		for _, pair := range node.Pairs {
			if !readOnlyCoordinate(pair.Key) || !readOnlyCoordinate(pair.Value) {
				return false
			}
		}
		return true
	case *ast.PropagateExpression:
		return readOnlyCoordinate(node.Operand)
	}
	return false
}
