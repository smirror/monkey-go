package ast

import (
	"maps"
	"monkey-go/src/token"
)

type DestructureStatement struct {
	SourceLocation
	Token      token.Token
	Pattern    *Pattern
	Annotation *TypeExpression
	Value      Expression
	Mutable    bool
	// Populated only by checked lowering. Each leaf has its own stable ID.
	ResolvedBindings map[Symbol]uint64
}

func (d *DestructureStatement) statementNode()       {}
func (d *DestructureStatement) TokenLiteral() string { return d.Token.Literal }
func (d *DestructureStatement) String() string {
	prefix := "let "
	if d.Mutable {
		prefix += "mut "
	}
	return prefix + d.Pattern.String() + annotationString(": ", d.Annotation) + " = " + d.Value.String() + ";"
}

func modifyDestructure(node *DestructureStatement, visit Modifier) *DestructureStatement {
	out := *node
	out.Pattern = visit(node.Pattern).(*Pattern)
	out.Annotation = modifyType(node.Annotation, visit)
	out.Value = modifyExpression(node.Value, visit)
	out.ResolvedBindings = maps.Clone(node.ResolvedBindings)
	return &out
}

// IsDestructure permits structural, irrefutable binding forms only.
// Tuple arity and the Unit leaf still have to agree with the subject type.
func (p *Pattern) IsDestructure() bool {
	switch p.Kind {
	case BindingPattern, WildcardPattern:
		return true
	case TuplePattern, StructPattern:
		return allDestructureElements(p.Elements)
	case LiteralPattern:
		_, unit := p.Literal.(*UnitLiteral)
		return unit
	default:
		return false
	}
}

func allDestructureElements(elements []*Pattern) bool {
	for _, element := range elements {
		if !element.IsDestructure() {
			return false
		}
	}
	return true
}
