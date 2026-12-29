package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// MacroOrigin is lexical provenance, not the runtime stack. An expansion
// can define a closure whose body runs after the expansion has returned.
type MacroOrigin struct {
	Expansion *ast.MacroExpansion
	Parent    *MacroOrigin
}

type CallKind uint8

const (
	UncheckedCall CallKind = iota
	ValueCall              // evaluate the entire callee, including any value subscript
	BindingCall
	FieldCall // callable value stored in a record or module
	TypeCall  // type-name conversion, not a value read
	TypeMemberCall
	IntrinsicCall
	MethodCall
	ImportedMethodCall
	ConstraintCall
)

// Call is keyed by the original expanded call (source span and ordered
// argument expressions). Resolve supplies Arguments and Origin. Only the
// final successful check publishes a dispatch kind and normalized callee.
// Signature, when present, includes self for methods; Arguments never does.
// Imported methods and constraints retain their unit/contract in Analysis.
type Call struct {
	Arguments []Argument
	Origin    *MacroOrigin
	Kind      CallKind
	Callee    ast.Expression
	Binding   BindingID
	Intrinsic string
	Signature *types.Type
	Result    *types.Type
}

func (c Call) Field() *ast.FieldExpression {
	field, _ := c.Callee.(*ast.FieldExpression)
	return field
}
