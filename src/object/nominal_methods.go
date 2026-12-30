package object

import (
	"maps"
	"monkey-go/src/types"
)

type methodIdentity struct {
	receiver types.ID
	name     string
}

// Each session owns one registry. Module initialization uses a transaction
// overlay: checked calls made during initialization can see the newly
// executed declarations, but a failed initialization publishes none of
// those registrations. Successfully initialized nested modules commit
// independently, just like the module value cache.
type nominalMethodRegistry struct {
	ready             map[methodIdentity]*Function
	pending           []map[methodIdentity]*Function
	associated        map[methodIdentity]Object
	pendingAssociated []map[methodIdentity]Object
}

func newNominalMethodRegistry() *nominalMethodRegistry {
	return &nominalMethodRegistry{ready: make(map[methodIdentity]*Function), associated: make(map[methodIdentity]Object)}
}

// ShareNominalMethods shares only the checked nominal registry, not
// lexical bindings, builtin capabilities or captured environments.
func (e *Environment) ShareNominalMethods(root *Environment) {
	e.methods = root.methods
}

// BeginNominalMethodTransaction must be finished once, in LIFO order.
// Engine sessions serialize all execution, including nested imports.
func (e *Environment) BeginNominalMethodTransaction() func(bool) {
	registry := e.methods
	registry.pending = append(registry.pending, make(map[methodIdentity]*Function))
	registry.pendingAssociated = append(registry.pendingAssociated, make(map[methodIdentity]Object))
	return func(commit bool) {
		last := len(registry.pending) - 1
		methods := registry.pending[last]
		registry.pending[last] = nil
		registry.pending = registry.pending[:last]
		associated := registry.pendingAssociated[last]
		registry.pendingAssociated[last] = nil
		registry.pendingAssociated = registry.pendingAssociated[:last]
		if commit {
			maps.Copy(registry.ready, methods)
			maps.Copy(registry.associated, associated)
		}
	}
}

func (r *nominalMethodRegistry) lookup(key methodIdentity) (*Function, bool) {
	for i := len(r.pending) - 1; i >= 0; i-- {
		if fn, ok := r.pending[i][key]; ok {
			return fn, true
		}
	}
	fn, ok := r.ready[key]
	return fn, ok
}

// Registration requires an executed checked declaration and a unique
// receiver/name. Concrete local calls still use their lexical binding;
// checked imported and constrained calls use this nominal registry.
func (e *Environment) RegisterNominalMethod(layout *types.Type, name string, fn *Function) bool {
	if (layout.Kind() != types.Struct && layout.Kind() != types.Enum && layout.Kind() != types.Defined) || layout.IsModuleNamespace() || name == "" || fn == nil || e.methods == nil {
		return false
	}
	key := methodIdentity{types.MethodReceiverKey(layout), name}
	if _, exists := e.methods.lookup(key); exists {
		return false
	}
	target := e.methods.ready
	if n := len(e.methods.pending); n != 0 {
		target = e.methods.pending[n-1]
	}
	target[key] = fn
	return true
}

func (e *Environment) LookupNominalMethod(receiver Object, name string) (*Function, bool) {
	if e.methods == nil {
		return nil, false
	}
	var layout *types.Type
	switch v := receiver.(type) {
	case *Record:
		layout = v.layout
	case *Enum:
		layout = v.layout
	case DefinedValue:
		layout = v.DefinedType()
	default:
		return nil, false
	}
	if fn, ok := e.methods.lookup(methodIdentity{layout.ID(), name}); ok {
		return fn, true
	}
	var match *Function
	visit := func(methods map[methodIdentity]*Function) bool {
		for key, fn := range methods {
			if key.name != name {
				continue
			}
			if _, matches := types.ReceiverArguments(types.MethodReceiver(fn.Signature), layout); !matches {
				continue
			}
			if match != nil && match != fn {
				return false
			}
			match = fn
		}
		return true
	}
	if !visit(e.methods.ready) {
		return nil, false
	}
	for _, pending := range e.methods.pending {
		if !visit(pending) {
			return nil, false
		}
	}
	return match, match != nil
}
