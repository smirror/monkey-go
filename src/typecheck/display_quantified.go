package typecheck

import (
	"fmt"
	"monkey-go/src/types"
	"strings"
)

func displayQuantified(typ *types.Type, outer map[types.ID]string) string {
	names := cloneOrMake(outer)
	used := make(map[string]bool)
	for _, name := range names {
		used[name] = true
	}
	bound := typ.BoundVariables()
	rendered := make([]string, len(bound))
	for i, variable := range bound {
		name := uniqueTypeParameterName(variable, i, used)
		names[variable.ID()] = name
		rendered[i] = name
		if bound:=variable.Constraint();bound!=nil {rendered[i]+=":"+bound.Name()}
	}
	body := displayType(typ.Arguments()[0], names)
	return "fn[" + strings.Join(rendered, ",") + "]" + strings.TrimPrefix(body, "fn")
}

func uniqueTypeParameterName(variable *types.Type, index int, used map[string]bool) string {
	name := variable.VariableName()
	if name == "" || strings.HasPrefix(name, "$impl$") {
		name = fmt.Sprintf("T%d", index+1)
	}
	for used[name] {
		name += "_"
	}
	used[name] = true
	return name
}
