package object

// Ref is an explicit shared mutable cell. Its zero value is not a language
// value. The interpreter is single-session/serialized, not thread-safe.
type Ref struct {
	value Object
}

func NewRef(value Object) (*Ref, bool) {
	if !validRefPayload(value) {
		return nil, false
	}
	return &Ref{value:value}, true
}

func validRefPayload(value Object) bool {
	return value != nil && value.Type() != NULL_OBJ
}

func (r *Ref) Type() ObjectType { return REF_OBJ }

// Do not dereference in Inspect: shared cells may participate in cycles.
func (r *Ref) Inspect() string { return "Ref(<shared>)" }

func (r *Ref) Read() (Object, bool) {
	if r == nil || !validRefPayload(r.value) {
		return nil, false
	}
	return r.value, true
}

func (r *Ref) Write(value Object) bool {
	if _, ok := r.Read(); !ok {
		return false
	}
	if !validRefPayload(value) {
		return false
	}
	r.value = value
	return true
}
