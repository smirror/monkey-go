package object

import "monkey-go/src/types"

// Associated values are shared with the nominal registry and commit only
// after module initialization succeeds. Family identities intentionally
// ignore instantiation: the closure is specialized at the checked call.
func (e *Environment) RegisterAssociated(owner types.ID, name string, value Object) bool {
	if owner == "" || name == "" || value == nil || e.methods == nil {
		return false
	}
	if _, exists := e.LookupAssociated(owner, name); exists {
		return false
	}
	target := e.methods.associated
	if n := len(e.methods.pendingAssociated); n != 0 {
		target = e.methods.pendingAssociated[n-1]
	}
	target[methodIdentity{owner, name}] = value
	return true
}
func (e *Environment) LookupAssociated(owner types.ID, name string) (Object, bool) {
	if owner == "" || e.methods == nil {
		return nil, false
	}
	key := methodIdentity{owner, name}
	for i := len(e.methods.pendingAssociated) - 1; i >= 0; i-- {
		if v, ok := e.methods.pendingAssociated[i][key]; ok {
			return v, true
		}
	}
	v, ok := e.methods.associated[key]
	return v, ok
}
