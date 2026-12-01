package object

// Option is an explicit optional value. Its zero value is None.
// Unit is a valid payload, distinct from the absent tag.
type Option struct {
	value   Object
	present bool
}

// NewSome constructs a present value. A nil host value or the legacy
// host Null is not a valid payload. Unit and nested Options are ordinary values.
func NewSome(value Object) (*Option, bool) {
	if value == nil || value.Type() == NULL_OBJ {
		return nil, false
	}
	return &Option{value: value, present: true}, true
}

func (o *Option) Type() ObjectType { return OPTION_OBJ }

func (o *Option) Get() (Object, bool) {
	return o.value, o.present
}

func (o *Option) Inspect() string {
	if !o.present {
		return "None"
	}
	return "Some(" + o.value.Inspect() + ")"
}
