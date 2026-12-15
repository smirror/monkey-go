package semantic

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"slices"
)

// BracketAlternatives keeps the diagnostics and captures of the two
// parses separate until receiver typing selects one. The ambiguous
// coordinates must be reads only: resolving them must not introduce
// bindings or control-flow changes into either alternative.
type BracketAlternatives struct {
	TypeDiagnostics []diagnostic.Diagnostic
	ValueDiagnostics []diagnostic.Diagnostic
	valueCaptures map[FrameID]map[BindingID]Capture
}

func (a *BracketAlternatives) InstallValueCaptures(analysis *Analysis) {
	for frame,captures:=range a.valueCaptures {
		maps.Copy(analysis.Frames[frame].Captures,captures)
	}
}

// The parser tries type syntax only before a call/member. A bare-name
// target has the existing lexical resolution rules. A field's type is
// not known until checking, so keep its two coordinate interpretations.
func (r *resolver) memberBracket(index *ast.IndexExpression,ctx context) bool {
	if _,ok:=index.Left.(*ast.FieldExpression);!ok || len(index.TypeArguments)==0 {return false}
	if !readOnlyCoordinates(index.Indices()) {
		// Macro substitution can turn a candidate into arbitrary runtime
		// syntax. Such coordinates retain ordinary value-index semantics.
		return false
	}
	r.expression(index.Left,ctx)
	r.captureMethodCandidates(index.Left.(*ast.FieldExpression).Name.Literal,ctx)
	r.bracketAlternatives(index,ctx)
	return true
}

func(r *resolver) bracketAlternatives(index *ast.IndexExpression,ctx context){
	alternatives:=&BracketAlternatives{}
	start:=len(r.result.Diagnostics)
	for _,arg:=range index.TypeArguments {r.typeSyntax(arg,ctx)}
	alternatives.TypeDiagnostics=slices.Clone(r.result.Diagnostics[start:])
	r.result.Diagnostics=r.result.Diagnostics[:start]
	if index.Index==nil {
		r.errorAt(index.Span(),"type-only arguments require a generic call or declared type member")
	} else {
		previous:=r.bracketCaptures
		r.bracketCaptures=make(map[FrameID]map[BindingID]Capture)
		r.subscriptCoordinates(index.Indices(),ctx)
		alternatives.valueCaptures=r.bracketCaptures
		r.bracketCaptures=previous
	}
	alternatives.ValueDiagnostics=slices.Clone(r.result.Diagnostics[start:])
	r.result.Diagnostics=r.result.Diagnostics[:start]
	r.result.MemberBrackets[index]=alternatives
}

func ambiguousBindingCall(index *ast.IndexExpression)bool{
	_,ok:=index.Left.(*ast.Identifier)
	return ok && readOnlyCoordinates(index.Indices())
}

func readOnlyCoordinates(coords []ast.Expression) bool {
	for _,expr:=range coords {
		switch node:=expr.(type) {
		case *ast.Identifier,*ast.UnitLiteral,*ast.IntegerLiteral,*ast.WideIntegerLiteral,*ast.FloatLiteral,*ast.StringLiteral,*ast.Boolean:
		case *ast.FieldExpression:
			if !readOnlyCoordinates([]ast.Expression{node.Left}) {return false}
		case *ast.IndexExpression:
			// Nested ambiguous alternatives are not a pure ordinary
			// value coordinate and must retain existing lexical rules.
			if len(node.TypeArguments)!=0 || !readOnlyCoordinates([]ast.Expression{node.Left}) || !readOnlyCoordinates(node.Indices()) {return false}
		default:
			return false
		}
	}
	return true
}
