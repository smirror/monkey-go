package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) structDeclaration(node *ast.StructStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {
		return nil
	}
	if len(node.TypeParameters) != 0 { return c.genericStructDeclaration(node) }
	fields := make([]types.Field, len(node.Fields))
	for i, field := range node.Fields {
		fields[i] = types.Field{Name: field.Name.Literal, Type: c.annotation(field.Type)}
	}
	layout, err := types.NewStruct(node.Name.Literal, fields)
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	c.declaredTypes[node.Name.Literal] = layout
	c.ownedNominals[layout.NominalIdentity()]=true
	return types.UnitType
}

func (c *checker) recordLiteral(node *ast.RecordLiteral, expected *types.Type, ret *returns) *types.Type {
	layout := c.constructionLayout(node.Type, expected)
	if layout.Kind() != types.Struct {
		c.errorAt(node.Type.Span(), "record construction requires a declared struct")
		return nil
	}
	c.requireRuntimeLayout(node.Type, layout)
	fields := recordFields{layout: layout, seen: make(map[string]bool)}
	exits := false
	for _, field := range node.Fields {
		expected := c.recordInitializerType(&fields, field)
		actual := c.expression(field.Value, expected, ret)
		if actual.Kind() == types.Never {
			exits = true
		}
	}
	c.requireRecordFields(node, fields)
	if exits {
		return types.NeverType
	}
	return c.solver.Resolve(layout)
}

type recordFields struct {
	layout *types.Type
	seen map[string]bool
}

func (c *checker) recordInitializerType(fields *recordFields, field ast.RecordField) *types.Type {
	name := field.Name.Literal
	if fields.seen[name] {
		c.errorAt(field.Name.Span, "duplicate initializer for field %s", name)
	}
	fields.seen[name] = true
	_, typ, ok := fields.layout.FieldIndex(name)
	if !ok {
		c.errorAt(field.Name.Span, "unknown field %s on %s", name, fields.layout.StructName())
	}
	return typ
}

func (c *checker) requireRecordFields(node *ast.RecordLiteral, fields recordFields) {
	for _, field := range fields.layout.Fields() {
		if !fields.seen[field.Name] {
			c.errorAt(node.Span(), "missing field %s on %s", field.Name, fields.layout.StructName())
		}
	}
}

func (c *checker) recordField(node *ast.FieldExpression, expected *types.Type, ret *returns) *types.Type {
	if qualifier,chosen:=c.typeMemberQualifier(node);chosen{
		if qualifier==nil{return nil}
		return c.typeMemberValue(node,qualifier,expected,ret)
	}
	receiver := c.expression(node.Left, nil, ret)
	if receiver.Kind() == types.Never {
		return receiver
	}
	if receiver == nil {
		return nil
	}
	if _, typ, ok := receiver.FieldIndex(node.Name.Literal); ok {
		return typ
	}
	if fn := c.methodValue(node, receiver); fn != nil {
		if c.result.methodValues == nil {
			c.result.methodValues = make(map[*ast.FieldExpression]int)
		}
		c.result.methodValues[node] = len(fn.Parameters())
		return fn
	}
	c.needShape(receiver)
	c.errorAt(node.Name.Span, "unknown field %s on %s", node.Name.Literal, Display(receiver))
	return nil
}
