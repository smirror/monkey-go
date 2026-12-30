package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Scalar type calls share the existing checked conversion semantics.
func (c *checker) typeConversion(node *ast.CallExpression, ret *returns) *types.Type {
	name := node.Function.(*ast.Identifier)
	if name.Value == "underlying" && c.declaredTypes[name.Value] == nil {
		return c.underlyingConversion(node, ret)
	}
	target := c.conversionTypeNamed(name.Value)
	if !types.ConversionTarget(target) {
		c.errorAt(name.Span(), "type %s is not a scalar conversion target", name.Value)
		return nil
	}
	return c.convertType(node, name, target, ret)
}

func (c *checker) convertType(node *ast.CallExpression, callee ast.Expression, target *types.Type, ret *returns) *types.Type {
	if !c.arity(node, 1, 1) {
		return nil
	}
	hint := definedConversionHint(node.Arguments[0], target)
	actual := c.expression(node.Arguments[0], hint, ret)
	c.note(callee, target)
	if actual.Kind() == types.Never {
		return actual
	}
	if !types.ExplicitConversion(c.solver.Resolve(actual), target) {
		c.conversionError(node, actual, target)
		return nil
	}
	return target
}

// Scalar type names have no callable or value members. Keep their
// diagnostics separate from enum variant resolution, without a second
// conversion grammar.
func (c *checker) scalarTypeNamed(name string) *types.Type {
	typ := c.conversionTypeNamed(name)
	if !types.ScalarConversionTarget(typ) {
		return nil
	}
	return typ
}
func (c *checker) conversionTypeNamed(name string) *types.Type {
	typ := c.declaredTypes[name]
	if typ == nil {
		typ, _ = types.SourcePrimitive(name)
	}
	if !types.ConversionTarget(typ) {
		return nil
	}
	return typ
}

func (c *checker) scalarMemberError(field *ast.FieldExpression, call bool) bool {
	name, ok := field.Left.(*ast.Identifier)
	if !ok {
		return false
	}
	target := c.scalarTypeNamed(name.Value)
	// Preserve the existing general enum diagnostic for types that had
	// no member syntax. Non-default widths previously exposed .from.
	if !types.FixedNumeric(target) {
		return false
	}
	if call {
		c.errorAt(field.Name.Span, "unknown type member %s on %s; use %s(value) for conversion", field.Name.Literal, Display(target), name.Value)
	} else {
		c.errorAt(field.Span(), "numeric type %s has no value member %s; use %s(value)", Display(target), field.Name.Literal, name.Value)
	}
	return true
}

// Module type exports have no runtime field. Only a checked immutable,
// eager lexical namespace can qualify the conversion, just as annotations
// and qualified enum constructors do. Ordinary exported values retain
// their existing callable path.
func (c *checker) moduleTypeConversion(node *ast.CallExpression, field *ast.FieldExpression, entry types.ExportedType, ret *returns) *types.Type {
	if !c.immutableConversionQualifier(field) {
		return nil
	}
	if !types.ConversionTarget(entry.Closed) {
		c.errorAt(field.Span(), "type %s is not a scalar conversion target", field.Name.Literal)
		return nil
	}
	c.result.Analysis.TypeCalls[node] = true
	c.result.CallModes[node] = make([]semantic.ArgumentMode, len(node.Arguments))
	return c.convertType(node, field, entry.Closed, ret)
}

func (c *checker) immutableConversionQualifier(field *ast.FieldExpression) bool {
	name, ok := field.Left.(*ast.Identifier)
	if !ok {
		c.errorAt(field.Left.Span(), "type qualifier must be an immutable eager module binding")
		return false
	}
	id := c.result.Analysis.References[name].Binding
	binding := c.result.Analysis.Bindings[id]
	if binding.Mutable || binding.ByName {
		c.errorAt(name.Span(), "type qualifier must be an immutable eager module binding")
		return false
	}
	return true
}
