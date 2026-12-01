package types

import "strings"

// SourceString renders a descriptor using Monkey source notation, independently
// of the stable internal ID encoding.
func SourceString(t *Type) string {
	switch t.Kind() {
	case Invalid:
		return "<invalid>"
	case Union:
		members := make([]string, 0, len(t.args))
		for _, member := range t.args {
			name := SourceString(member)
			if member.Kind() == Function {
				name = "(" + name + ")"
			}
			members = append(members, name)
		}
		return strings.Join(members, " | ")
	case Function:
		params := make([]string, len(t.params))
		for i, param := range t.params {
			params[i] = SourceString(param.Type)
			if param.ByName {
				params[i] = "lazy " + params[i]
			}
		}
		return "fn(" + strings.Join(params, ", ") + ") -> " + SourceString(t.args[0])
	case Array, HashMap, Option, Result, Tuple, Ref:
		name, _ := constructor(t.Kind())
		args := make([]string, len(t.args))
		for i, arg := range t.args {
			args[i] = SourceString(arg)
		}
		return name + "[" + strings.Join(args, ", ") + "]"
	default:
		return t.String()
	}
}
