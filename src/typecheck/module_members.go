package typecheck

import (
	"cmp"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

func findImportedMethod(imports map[types.ID]*types.Type,key methodKey) (types.ModuleMethod,bool) {
	for _,ns:=range imports {
		for _,m:=range ns.PublicModuleMembers().Methods {
			if types.MethodReceiverKey(m.Receiver)==key.receiver && m.Name==key.name {return m,true}
		}
	}
	return types.ModuleMethod{},false
}

func findImportedImpl(imports map[types.ID]*types.Type,key implKey) (types.ModuleImpl,bool) {
	for _,ns:=range imports {
		for _,impl:=range ns.PublicModuleMembers().Impls {
			if types.MethodReceiverKey(impl.Receiver)==key.receiver && impl.Contract.ID()==key.contract {return impl,true}
		}
	}
	return types.ModuleImpl{},false
}

func boundMethodSignature(fn *types.Type) *types.Type {
	if fn.Kind()!=types.Function || len(fn.Parameters())==0 {return nil}
	return functionType(fn.Parameters()[1:],fn.Arguments()[0])
}

// Only a direct immutable root import activates public method and impl
// signatures. Type-only uses and imports in deferred bodies do not create
// ambient conformance. Replace the map to preserve declaration-order views.
func (c *checker) activateModule(ns *types.Type,site *ast.LetStatement) {
	if c.moduleImports[ns.ID()]!=nil {return}
	for _,m:=range ns.PublicModuleMembers().Methods {
		key:=methodKey{types.MethodReceiverKey(m.Receiver),m.Name}
		localConflict:=false
		for existing,id:=range c.methods{
			if existing.name==m.Name&&types.ReceiverTemplatesOverlap(m.Receiver,types.MethodReceiver(c.solver.Resolve(c.bindings[id]))){localConflict=true;break}
		}
		if localConflict {
			c.errorAt(site.Span(),"module import conflicts with local method %s on %s",m.Name,Display(m.Receiver))
			return
		}
		for _,old:=range c.moduleImports{
			for _,previous:=range old.PublicModuleMembers().Methods{
				if previous.Name==m.Name&&types.ReceiverTemplatesOverlap(previous.Receiver,m.Receiver)&&
					(types.MethodReceiverKey(previous.Receiver)!=key.receiver||!types.Equal(previous.Signature,m.Signature)){
					c.errorAt(site.Span(),"conflicting imported method %s",m.Name);return
				}
			}
		}
	}
	for _,impl:=range ns.PublicModuleMembers().Impls {
		for _,local:=range c.impls{
			if local.contract.ID()==impl.Contract.ID()&&types.ReceiverTemplatesOverlap(local.receiver,impl.Receiver){
				c.errorAt(site.Span(),"module import conflicts with local impl of %s",impl.Contract.Name());return
			}
		}
	}
	c.moduleImports=maps.Clone(c.moduleImports)
	c.moduleImports[ns.ID()]=ns
}

func (c *checker) validMethodOwner(layout *types.Type,span token.Span,kind string) bool {
	if (layout.Kind()!=types.Struct && layout.Kind()!=types.Enum && layout.Kind()!=types.Defined) || layout.IsModuleNamespace() {
		c.errorAt(span,"%s receiver requires a declared struct or enum or defined type",kind)
		return false
	}
	if c.ownedNominals[layout.NominalIdentity()] {return true}
	// Prevent two independent dependency modules from installing competing
	// extensions on the same foreign receiver. The entry session may extend
	// types from its explicitly activated imports, subject to duplicate checks.
	if !c.moduleDefinition {
		for _,ns:=range c.moduleImports {
			if ns.OwnsExportedNominal(layout) {return true}
		}
	}
	c.errorAt(span,"%s receiver must be locally declared or, in the entry program, from its activated defining module import",kind)
	return false
}

// PublicModuleMembers publishes signatures and explicit conformances only
// for exported receiver types, including concrete applications of a public
// generic family and re-exported closed aliases. No lexical IDs cross units.
func (s *State) PublicModuleMembers(exported map[string]types.ExportedType) types.ModuleMembers {
	methods:=make(map[methodKey]types.ModuleMethod)
	associated:=make(map[methodKey]types.ModuleAssociated)
	impls:=make(map[implKey]types.ModuleImpl)
	for _,ns:=range s.moduleImports {
		members:=ns.PublicModuleMembers()
		for _,m:=range members.Associated{
			if types.ExportsNominal(exported,m.Owner){associated[methodKey{m.Owner.ID(),m.Name}]=m}
		}
		for _,m:=range members.Methods {
			if types.ExportsNominal(exported,m.Receiver) {methods[methodKey{types.MethodReceiverKey(m.Receiver),m.Name}]=m}
		}
		for _,impl:=range members.Impls {
			if types.ExportsNominal(exported,impl.Receiver) {impls[implKey{types.MethodReceiverKey(impl.Receiver),impl.Contract.ID()}]=impl}
		}
	}
	for key,id:=range s.methods {
		fn:=s.bindings[id]
		receiver:=types.MethodReceiver(fn)
		if receiver==nil{continue}
		if types.ExportsNominal(exported,receiver) {
			sig:=fn
			if fn.Kind()!=types.Quantified{sig=boundMethodSignature(fn)}
			methods[key]=types.ModuleMethod{Receiver:receiver,Name:key.name,Signature:sig}
		}
	}
	for key,impl:=range s.impls {
		if types.ExportsNominal(exported,impl.receiver) {
			impls[key]=types.ModuleImpl{Receiver:impl.receiver,Contract:impl.contract}
		}
	}
	for key,id:=range s.associated{
		for _,entry:=range exported{
			if entry.Closed!=nil&&entry.Closed.ID()==key.receiver{
				associated[key]=types.ModuleAssociated{Owner:entry.Closed,Name:key.name,Type:s.bindings[id]}
			}
		}
	}
	out:=types.ModuleMembers{Methods:slices.Collect(maps.Values(methods)),Impls:slices.Collect(maps.Values(impls)),Associated:slices.Collect(maps.Values(associated))}
	slices.SortFunc(out.Associated,func(a,b types.ModuleAssociated)int{
		if order:=cmp.Compare(a.Owner.ID(),b.Owner.ID());order!=0{return order}
		return cmp.Compare(a.Name,b.Name)
	})
	slices.SortFunc(out.Methods,func(a,b types.ModuleMethod)int {
		if order:=cmp.Compare(a.Receiver.ID(),b.Receiver.ID());order!=0 {return order}
		return cmp.Compare(a.Name,b.Name)
	})
	slices.SortFunc(out.Impls,func(a,b types.ModuleImpl)int {
		if order:=cmp.Compare(a.Receiver.ID(),b.Receiver.ID());order!=0 {return order}
		return cmp.Compare(a.Contract.ID(),b.Contract.ID())
	})
	return out
}

// A failed runtime submission cannot leave an uninitialized module's
// method/impl signatures enabled for a subsequent submission.
func (s *State) WithInitializedModules(ready map[types.ID]bool) *State {
	out:=*s
	out.moduleImports=maps.Clone(s.moduleImports)
	maps.DeleteFunc(out.moduleImports,func(id types.ID,_ *types.Type)bool{return !ready[id]})
	return &out
}
