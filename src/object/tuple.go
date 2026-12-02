package object

import "strings"

// Tuple is a fixed-length, positional value. It is not an Array, is not
// hashable, and provides no language operation that changes its elements.
type Tuple struct {
	Elements []Object
}

func (t *Tuple) Type() ObjectType { return TUPLE_OBJ }

func (t *Tuple) Inspect() string {
	items := make([]string, len(t.Elements))
	for i, element := range t.Elements {
		items[i] = element.Inspect()
	}
	body := strings.Join(items, ", ")
	if len(items) == 1 {
		body += ","
	}
	return "(" + body + ")"
}
