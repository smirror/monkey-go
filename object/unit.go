package object

// Unit has exactly one language value, (). It is distinct from absence and
// from the host's nil. It does not implement Hashable.
type Unit struct{}

func (u *Unit) Type() ObjectType { return UNIT_OBJ }
func (u *Unit) Inspect() string  { return "()" }
