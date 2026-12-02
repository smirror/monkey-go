package ast

import "strings"

func patternLiteralString(literal Expression) string {
	if text, ok := literal.(*StringLiteral); ok {
		escaped := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\r", "\\r", "\t", "\\t")
		return "\"" + escaped.Replace(text.Value) + "\""
	}
	return literal.String()
}
