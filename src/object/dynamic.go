package object

import "monkey-go/src/types"

// DynamicValue is an immutable existential package. The enclosed nominal
// value retains ordinary value semantics; Ref payloads retain their identity.
type DynamicValue struct {
	contract *types.Interface
	layout *types.Type
	value Object
}
func (d *DynamicValue) Type() ObjectType {return "DYN"}
func (d *DynamicValue) Inspect() string {return "dyn "+d.contract.Name()+"("+d.value.Inspect()+")"}
func (d *DynamicValue) Contract() *types.Interface {return d.contract}
func (d *DynamicValue) Layout() *types.Type {return d.layout}
func (d *DynamicValue) Value() Object {return d.value}

func nominalDescriptor(value Object) *types.Type {
	switch v:=value.(type) {
	case *Record:return v.layout
	case *Enum:return v.layout
	case DefinedValue:return v.DefinedType()
	default:return nil
	}
}

func NewDynamicValue(contract *types.Interface,value Object)(*DynamicValue,bool){
	if contract==nil{return nil,false}
	if d,ok:=value.(*DynamicValue);ok {
		return d,d.contract.Includes(contract)
	}
	layout:=nominalDescriptor(value)
	if layout==nil||layout.IsModuleNamespace(){return nil,false}
	return &DynamicValue{contract:contract,layout:layout,value:value},true
}
