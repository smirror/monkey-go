package ast

func modifyStruct(node *StructStatement, visit Modifier) *StructStatement {
	out := *node
	if node.TypeParameters != nil {
		out.TypeParameters = modifyNodes(node.TypeParameters, visit)
	}
	out.Fields = make([]StructField, len(node.Fields))
	for i, field := range node.Fields {
		out.Fields[i] = StructField{Name: field.Name, Type: modifyType(field.Type, visit)}
		if field.Shape != nil {
			out.Fields[i].Shape = modifyNodes(field.Shape, visit)
		}
	}
	return &out
}

func modifyRecord(node *RecordLiteral, visit Modifier) *RecordLiteral {
	out := *node
	out.Type = modifyType(node.Type, visit)
	out.Fields = make([]RecordField, len(node.Fields))
	for i, field := range node.Fields {
		out.Fields[i] = RecordField{Name: field.Name, Value: modifyExpression(field.Value, visit)}
	}
	return &out
}

func modifyField(node *FieldExpression, visit Modifier) *FieldExpression {
	out := *node
	out.Left = modifyExpression(node.Left, visit)
	return &out
}
