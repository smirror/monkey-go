package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalRecordLiteral(node *ast.RecordLiteral, env *object.Environment) object.Object {
	if node.Layout.Kind() != types.Struct {
		return newError("record construction requires static checking")
	}
	values := make([]object.Object, len(node.Layout.Fields()))
	for _, field := range node.Fields {
		index, _, ok := node.Layout.FieldIndex(field.Name.Literal)
		if !ok {
			return newError("invalid checked field: %s", field.Name.Literal)
		}
		value := eval(field.Value, env)
		if isEvaluationExit(value) {
			return value
		}
		values[index] = value
	}
	record, ok := object.NewRecord(node.Layout, values)
	if !ok {
		return newError("invalid checked record layout")
	}
	return record
}

// Unchecked modules expose a map, not a checked namespace record. Only
// selective imports get this lookup; ordinary map field access is unchanged.
func selectImport(exports *object.HashMap, name string) object.Object {
	key := &object.String{Value: name}
	pair, ok := exports.Pairs[key.HashKey()]
	if !ok {
		return newError("unknown module export %s", name)
	}
	return pair.Value
}

func evalRecordField(node *ast.FieldExpression, env *object.Environment) object.Object {
	if node.AssociatedOwner != "" {
		return evalAssociated(node, env)
	}
	if node.NumericParseTarget != nil {
		return builtin.NumericParser(node.NumericParseTarget)
	}
	if target := uncheckedNumericParse(node, env); target != nil {
		return builtin.NumericParser(target)
	}
	if tag := uncheckedConstructor(node, env); tag != "" {
		return applyBuiltinConstructor(tag, nil)
	}
	value := eval(node.Left, env)
	if isEvaluationExit(value) {
		return value
	}
	return lookupRecordField(node, value)
}

func lookupRecordField(node *ast.FieldExpression, value object.Object) object.Object {
	if exports, ok := value.(*object.HashMap); ok && node.ImportMember {
		return selectImport(exports, node.Name.Literal)
	}
	record, ok := value.(*object.Record)
	if !ok {
		return newError("field access requires RECORD, got %s", value.Type())
	}
	field, ok := record.Get(node.Name.Literal)
	if !ok {
		return newError("unknown field %s", node.Name.Literal)
	}
	return field
}
