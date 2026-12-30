package object

import "monkey-go/src/types"

// DynamicValue is an immutable existential package. The enclosed
// value retains ordinary value semantics, including closure identity.
type DynamicValue struct {
	contract *types.Interface
	layout   *types.Type
	value    Object
}

func (d *DynamicValue) Type() ObjectType { return "DYN" }
func (d *DynamicValue) Inspect() string {
	return d.contract.DynamicName() + "(" + d.value.Inspect() + ")"
}
func (d *DynamicValue) Contract() *types.Interface { return d.contract }
func (d *DynamicValue) Layout() *types.Type        { return d.layout }
func (d *DynamicValue) Value() Object              { return d.value }

func nominalDescriptor(value Object) *types.Type {
	switch v := value.(type) {
	case *Record:
		return v.layout
	case *Enum:
		return v.layout
	case DefinedValue:
		return v.DefinedType()
	default:
		return nil
	}
}

// PackDynamicValue preserves the checked descriptor of structural values,
// even if no element is available at runtime (for example, an empty Array).
func PackDynamicValue(contract *types.Interface, layout *types.Type, value Object) (*DynamicValue, bool) {
	if !types.IntrinsicReceiver(layout) {
		return NewDynamicValue(contract, value)
	}
	if !types.ValidIntrinsicImpl(layout, contract) || !definedPayloadMatches(layout, value) {
		return nil, false
	}
	return &DynamicValue{contract: contract, layout: layout, value: value}, true
}

func NewDynamicValue(contract *types.Interface, value Object) (*DynamicValue, bool) {
	if contract == nil {
		return nil, false
	}
	if d, ok := value.(*DynamicValue); ok {
		return d, d.contract.Includes(contract)
	}
	layout := nominalDescriptor(value)
	if layout == nil || layout.IsModuleNamespace() {
		return nil, false
	}
	return &DynamicValue{contract: contract, layout: layout, value: value}, true
}
