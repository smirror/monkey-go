package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"maps"
	"slices"
)

// The map is a declaration-order snapshot. The checker replaces (rather
// than mutates) the method map at every new method declaration.
type constraintObligation struct {
	argument *types.Type
	contract *types.Interface
	span token.Span
	methods map[methodKey]semantic.BindingID
}

func (c *checker) interfaceDeclaration(node *ast.InterfaceStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {return nil}
	requirements:=make([]types.Requirement,len(node.Methods))
	for i,m:=range node.Methods {
		requirements[i]=types.Requirement{Name:m.Name.Literal,Signature:c.annotation(m.Signature)}
	}
	contract,err:=types.NewInterface(node.Name.Literal,requirements)
	if err!=nil {
		c.errorAt(node.Span(),"%s",err.Error())
		return nil
	}
	c.interfaces[node.Name.Literal]=contract
	return types.UnitType
}

func (c *checker) instantiate(poly *types.Type,span token.Span) *types.Type {
	fn,replacements:=types.InstantiateWithBindings(poly)
	if replacements==nil {return fn}
	vars:=make(map[types.ID]*types.Type)
	for _,v:=range poly.BoundVariables() {vars[v.ID()]=v}
	c.addConstraintObligations(vars,replacements,span)
	return fn
}

func (c *checker) addConstraintObligations(vars,replacements map[types.ID]*types.Type,span token.Span) {
	for _,id:=range slices.Sorted(maps.Keys(replacements)) {
		if bound:=vars[id].Constraint();bound!=nil {
			c.obligations=append(c.obligations,constraintObligation{
				argument:replacements[id],contract:bound,span:span,methods:c.methods,
			})
		}
	}
}

func (c *checker) checkObligations() bool {
	for _,obligation:=range c.obligations {
		actual:=c.solver.Resolve(obligation.argument)
		if !c.satisfiesConstraint(actual,obligation) {return false}
	}
	return true
}

func (c *checker) satisfiesConstraint(actual *types.Type,o constraintObligation) bool {
	if actual.Kind()==types.Variable {
		if c.solver.IsRigid(actual.ID()) && actual.Constraint().Includes(o.contract) {
			c.result.Analysis.ConstraintWitnesses=append(c.result.Analysis.ConstraintWitnesses,semantic.ConstraintWitness{Span:o.span,Argument:actual,Contract:o.contract})
			return true
		}
		c.errorAt(o.span,"cannot infer a type satisfying interface %s; provide a concrete type or compatible constraint",o.contract.Name())
		return false
	}
	if actual.Kind()!=types.Struct && actual.Kind()!=types.Enum {
		c.errorAt(o.span,"%s does not satisfy interface %s: requires nominal method implementations",Display(actual),o.contract.Name())
		return false
	}
	witness:=make(map[string]semantic.BindingID)
	for _,m:=range o.contract.Methods() {
		id:=o.methods[methodKey{actual.ID(),m.Name}]
		fn:=c.solver.Resolve(c.bindings[id])
		if fn.Kind()!=types.Function || len(fn.Parameters())==0 {
			c.errorAt(o.span,"%s does not satisfy interface %s: missing method %s",Display(actual),o.contract.Name(),m.Name)
			return false
		}
		bound:=functionType(fn.Parameters()[1:],fn.Arguments()[0])
		if !types.Equal(bound,m.Signature) {
			c.errorAt(o.span,"%s does not satisfy interface %s: method %s has %s, expected %s",Display(actual),o.contract.Name(),m.Name,Display(bound),Display(m.Signature))
			return false
		}
		witness[m.Name]=id
	}
	c.result.Analysis.ConstraintWitnesses=append(c.result.Analysis.ConstraintWitnesses,semantic.ConstraintWitness{Span:o.span,Argument:actual,Contract:o.contract,Methods:witness})
	return true
}

func (c *checker) constrainedMethodCall(node *ast.CallExpression,field *ast.FieldExpression,contract *types.Interface,ret *returns) *types.Type {
	fn,ok:=contract.Method(field.Name.Literal)
	if !ok {
		c.errorAt(field.Name.Span,"interface %s has no method %s",contract.Name(),field.Name.Literal)
		return nil
	}
	c.note(field,fn)
	c.result.Analysis.ConstraintCalls[node]=contract
	return c.callFunction(node,fn,ret)
}
