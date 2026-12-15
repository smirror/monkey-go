package types

// Count expanded descriptor occurrences without expanding nominal layouts.
// The latter already have independent recursive-type validation. Simultaneous
// substitution must not recursively substitute a caller's argument again.
func WithinExpansionBudget(target *Type, replacements map[ID]*Type) bool {
	budget := 4096
	var visit func(*Type, int, bool) bool
	visit = func(t *Type, depth int, substitute bool) bool {
		budget--
		if t == nil || budget < 0 || depth > 128 {
			return false
		}
		if substitute && t.Kind() == Variable {
			if arg := replacements[t.ID()]; arg != nil {
				return visit(arg, depth+1, false)
			}
		}
		for _, arg := range t.Arguments() {
			if !visit(arg, depth+1, substitute) {
				return false
			}
		}
		for _, param := range t.Parameters() {
			if !visit(param.Type, depth+1, substitute) {
				return false
			}
		}
		return true
	}
	return visit(target, 0, true)
}
