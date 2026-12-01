package object

// Result is a tagged success or recoverable failure, not an evaluator Error.
// The zero value is an explicit uninitialized failure for Go hosts.
type Result struct {
	value   Object
	success bool
}

// NewResult rejects legacy host Null, host nil and evaluator diagnostics as payloads.
// Unit is an ordinary payload.
// An Err payload is an ordinary value, not an automatically propagated Error.
func NewResult(value Object, success bool) (*Result, bool) {
	if !validResultPayload(value) {
		return nil, false
	}
	return &Result{value: value, success: success}, true
}

func validResultPayload(value Object) bool {
	if value == nil {
		return false
	}
	switch value.Type() {
	case NULL_OBJ, ERROR_OBJ:
		return false
	default:
		return true
	}
}

func (r *Result) Type() ObjectType { return RESULT_OBJ }

// Get returns the payload (even on failure) and the success tag.
func (r *Result) Get() (Object, bool) {
	if r.value == nil {
		return &String{Value: "uninitialized_result"}, false
	}
	return r.value, r.success
}

func (r *Result) Inspect() string {
	value, success := r.Get()
	if success {
		return "Ok(" + value.Inspect() + ")"
	}
	return "Err(" + value.Inspect() + ")"
}
