package types

// WithinExpansionBudget counts descriptor occurrences without expanding
// nominal layouts. Simultaneous substitution visits each replacement as-is.
func WithinExpansionBudget(target *Type, replacements map[ID]*Type) bool {
	budget := 4096
	var exceeds func(*Type, int, map[ID]*Type) bool
	exceeds = func(t *Type, depth int, sub map[ID]*Type) bool {
		budget--
		if t == nil {
			return true
		}
		if budget < 0 || depth > 128 {
			return true
		}
		if t.Kind() == Variable {
			if arg := sub[t.ID()]; arg != nil {
				return exceeds(arg, depth+1, nil)
			}
		}
		return t.anyChild(func(child *Type) bool { return exceeds(child, depth+1, sub) })
	}
	return !exceeds(target, 0, replacements)
}
