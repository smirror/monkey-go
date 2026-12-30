package typecheck

import (
	"fmt"
	"monkey-go/src/types"
	"strings"
)

func (r typeRenderer) quantified(typ *types.Type) string {
	r.names = cloneOrMake(r.names)
	used := make(map[string]bool)
	for _, name := range r.names {
		used[name] = true
	}
	bound := typ.BoundVariables()
	rendered := make([]string, len(bound))
	for i, variable := range bound {
		name := uniqueTypeParameterName(variable, i, used)
		r.names[variable.ID()] = name
		rendered[i] = name
		if variable.IsNatural() {
			rendered[i] = "const " + name
		}
		if bound := variable.Constraint(); bound != nil {
			rendered[i] += ":" + bound.Name()
		}
	}
	body := r.render(typ.Arguments()[0])
	return "fn<" + strings.Join(rendered, ",") + ">" + strings.TrimPrefix(body, "fn")
}

func uniqueTypeParameterName(variable *types.Type, index int, used map[string]bool) string {
	name := variable.VariableName()
	if name == "" {
		name = fmt.Sprintf("T%d", index+1)
	}
	for used[name] {
		name += "_"
	}
	used[name] = true
	return name
}
