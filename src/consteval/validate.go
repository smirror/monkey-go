// Package consteval evaluates only a closed, explicitly whitelisted
// subset of expressions. It never calls the general interpreter or host I/O.
package consteval

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

const (
	maxNodes       = 4096
	maxDepth       = 128
	maxStringBytes = 64 * 1024
	maxTotalBytes  = 1024 * 1024
)

type Lookup func(*ast.Identifier) ast.Expression

// MemberLookup authorizes only previously folded, statically resolved
// type-associated constants. It never evaluates the receiver of a field.
type MemberLookup func(*ast.FieldExpression) ast.Expression

// ConversionLookup authorizes only source calls resolved as scalar type
// conversions. Frozen constants may carry their own checked target.
type ConversionLookup func(*ast.CallExpression) *types.Type

type Failure struct {
	Span    token.Span
	Message string
}

func fail(node ast.Node, format string, args ...any) *Failure {
	f := &Failure{Message: fmt.Sprintf(format, args...)}
	if node != nil {
		f.Span = node.Span()
	}
	return f
}

// Validate visits even unselected branches, so short-circuiting cannot
// conceal a runtime dependency or an effectful expression. Fold separately
// applies the ordinary lazy evaluation of logical and conditional operators.
func Validate(expr ast.Expression, lookup Lookup) *Failure {
	return ValidateConversions(expr, lookup, nil)
}

func ValidateConversions(expr ast.Expression, lookup Lookup, conversion ConversionLookup) *Failure {
	return ValidateReferences(expr, lookup, conversion, nil)
}

func ValidateReferences(expr ast.Expression, lookup Lookup, conversion ConversionLookup, member MemberLookup) *Failure {
	return ValidateCandidates(expr, lookup, func(n *ast.CallExpression) bool {
		return types.ConversionTarget(conversionTarget(n, conversion))
	}, member)
}

// ValidateCandidates checks syntax before the checker knows the result of
// an argument-dependent conversion. Folding still requires an exact target.
func ValidateCandidates(expr ast.Expression, lookup Lookup, candidate func(*ast.CallExpression) bool, member MemberLookup) *Failure {
	v := validator{lookup: lookup, candidate: candidate, member: member}
	return v.expression(expr, 0)
}

type validator struct {
	lookup    Lookup
	candidate func(*ast.CallExpression) bool
	member    MemberLookup
	nodes     int
}

func (v *validator) expression(expr ast.Expression, depth int) *Failure {
	v.nodes++
	if v.nodes > maxNodes || depth > maxDepth {
		return fail(expr, "constant expression exceeds evaluation limit")
	}
	switch n := expr.(type) {
	case *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral, *ast.FixedLiteral, *ast.Boolean, *ast.StringLiteral, *ast.UnitLiteral:
		return nil
	case *ast.Identifier:
		return v.reference(n, depth)
	case *ast.FieldExpression:
		var value ast.Expression
		if v.member != nil {
			value = v.member(n)
		}
		if value == nil {
			return fail(n, "constant expression may reference only previously declared associated constants")
		}
		if failure := v.expression(value, depth+1); failure != nil {
			return fail(n, "%s", failure.Message)
		}
		return nil
	case *ast.CallExpression:
		return v.conversionExpression(n, depth)
	case *ast.PrefixExpression:
		switch n.Operator {
		case "-", "!", "~":
			return v.expression(n.Right, depth+1)
		}
		return fail(n, "operator %s is not allowed in a constant expression", n.Operator)
	case *ast.InfixExpression:
		if !allowedInfix(n.Operator) {
			return fail(n, "operator %s is not allowed in a constant expression", n.Operator)
		}
		if f := v.expression(n.Left, depth+1); f != nil {
			return f
		}
		return v.expression(n.Right, depth+1)
	case *ast.ArrayLiteral:
		return v.sequence(n.Elements, depth)
	case *ast.TupleLiteral:
		return v.sequence(n.Elements, depth)
	case *ast.MatrixLiteral:
		if !n.ValidShape() {
			return fail(n, "invalid rectangular matrix shape")
		}
		return v.sequence(n.Elements, depth)
	case *ast.IfExpression:
		if f := v.expression(n.Condition, depth+1); f != nil {
			return f
		}
		if f := v.block(n, n.Consequence, depth); f != nil {
			return f
		}
		return v.block(n, n.Alternative, depth)
	case *ast.MacroExpansion:
		return v.block(n, n.Body, depth)
	default:
		return fail(expr, "expression %T is not allowed in a constant expression", expr)
	}
}

func (v *validator) sequence(elements []ast.Expression, depth int) *Failure {
	for _, element := range elements {
		if f := v.expression(element, depth+1); f != nil {
			return f
		}
	}
	return nil
}

func singleExpression(block *ast.BlockStatement) ast.Expression {
	if block == nil || len(block.Statements) != 1 {
		return nil
	}
	if stmt, ok := block.Statements[0].(*ast.ExpressionStatement); ok {
		return stmt.Expression
	}
	return nil
}

func (v *validator) block(owner ast.Node, block *ast.BlockStatement, depth int) *Failure {
	expr := singleExpression(block)
	if expr == nil {
		return fail(owner, "constant branches and macro expansions require one expression without statements")
	}
	return v.expression(expr, depth+1)
}

func allowedInfix(operator string) bool {
	switch operator {
	case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		return true
	default:
		return false
	}
}

func (v *validator) reference(n *ast.Identifier, depth int) *Failure {
	var value ast.Expression
	if v.lookup != nil {
		value = v.lookup(n)
	}
	if value == nil {
		return fail(n, "constant expression may reference only previously declared constants: %s", n.Value)
	}
	// Count expanded references before type inference, including those
	// in skipped branches. Earlier snapshots contain only literal trees.
	if failure := v.expression(value, depth+1); failure != nil {
		return fail(n, "%s", failure.Message)
	}
	return nil
}

// Source calls must be authorized by the checker. A target stored on
// a synthetic folded AST is never populated by the source parser.
func conversionTarget(node *ast.CallExpression, lookup ConversionLookup) *types.Type {
	if node.ConversionTarget != nil {
		return node.ConversionTarget
	}
	if lookup != nil {
		return lookup(node)
	}
	return nil
}

func (v *validator) conversionExpression(n *ast.CallExpression, depth int) *Failure {
	allowed := v.candidate != nil && v.candidate(n)
	if len(n.Arguments) != 1 || !allowed {
		return fail(n, "expression %T is not allowed in a constant expression", n)
	}
	return v.expression(n.Arguments[0], depth+1)
}
