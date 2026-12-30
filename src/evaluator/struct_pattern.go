package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func matchStruct(p *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	if p.StructLayout.Kind() != types.Struct {
		return false, newError("struct patterns require static checking")
	}
	record, ok := value.(*object.Record)
	if !ok || !record.HasLayout(p.StructLayout) {
		return false, nil
	}
	for i, field := range p.FieldNames {
		v, ok := record.Get(field.Literal)
		if !ok {
			return false, newError("invalid checked struct pattern")
		}
		matched, err := matchValue(p.Elements[i], v, env)
		if !matched || err != nil {
			return matched, err
		}
	}
	return true, nil
}
