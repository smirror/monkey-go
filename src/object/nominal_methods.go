package object

import "monkey-go/src/types"

type methodIdentity struct {
	receiver types.ID
	name string
}

// Methods are installed only by an executed, checked declaration. The
// registry is session-local and append-only, shared by captured environments.
// This permits erased generic code to dispatch to types declared later,
// without changing its captured lexical value bindings.
func (e *Environment) RegisterNominalMethod(layout *types.Type,name string,fn *Function) bool {
	if (layout.Kind()!=types.Struct && layout.Kind()!=types.Enum) || name=="" || fn==nil || e.methods==nil {
		return false
	}
	key:=methodIdentity{layout.ID(),name}
	if _,exists:=e.methods[key];exists {return false}
	e.methods[key]=fn
	return true
}

func (e *Environment) LookupNominalMethod(receiver Object,name string) (*Function,bool) {
	var layout *types.Type
	switch v:=receiver.(type) {
	case *Record:
		layout=v.layout
	case *Enum:
		layout=v.layout
	default:
		return nil,false
	}
	fn,ok:=e.methods[methodIdentity{layout.ID(),name}]
	return fn,ok
}
