package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

// The implementation map is a declaration-order snapshot, replaced rather
// than mutated whenever an explicit implementation is registered.
type constraintObligation struct {
	argument      *types.Type
	contract      *types.Interface
	span          token.Span
	impls         map[implKey]implementation
	moduleImports map[types.ID]*types.Type
}

func (c *checker) interfaceDeclaration(node *ast.InterfaceStatement) *types.Type {
	if !c.typeNameAvailable(node.Name) {
		return nil
	}
	var contract *types.Interface
	var err error
	if len(node.Embedded) != 0 {
		parts := c.interfaceNames(node.Embedded)
		if parts == nil {
			return nil
		}
		contract, err = types.ComposeInterface(node.Name.Literal, parts...)
	} else {
		requirements := make([]types.Requirement, len(node.Methods))
		for i, m := range node.Methods {
			requirements[i] = types.Requirement{Name: m.Name.Literal, Signature: c.annotation(m.Signature)}
		}
		contract, err = types.NewInterface(node.Name.Literal, requirements)
	}
	if err != nil {
		c.errorAt(node.Span(), "%s", err.Error())
		return nil
	}
	c.interfaces[node.Name.Literal] = contract
	return types.UnitType
}

func (c *checker) instantiate(poly *types.Type, span token.Span) *types.Type {
	fn, replacements := types.InstantiateWithBindings(poly)
	if replacements == nil {
		return fn
	}
	if c.returnUses != nil {
		c.returnUses.trackInstantiation(replacements)
	}
	vars := make(map[types.ID]*types.Type)
	for _, v := range poly.BoundVariables() {
		vars[v.ID()] = v
	}
	c.addConstraintObligations(vars, replacements, span)
	return fn
}

func (c *checker) addConstraintObligations(vars, replacements map[types.ID]*types.Type, span token.Span) {
	for _, id := range slices.Sorted(maps.Keys(replacements)) {
		if bound := vars[id].Constraint(); bound != nil {
			c.obligations = append(c.obligations, constraintObligation{
				argument: replacements[id], contract: bound, span: span, impls: c.impls, moduleImports: c.moduleImports,
			})
		}
	}
}

func (c *checker) checkObligations() bool {
	for _, obligation := range c.obligations {
		actual := c.solver.Resolve(obligation.argument)
		if !c.satisfiesConstraint(actual, obligation) {
			return false
		}
	}
	return true
}

func (c *checker) satisfiesConstraint(actual *types.Type, o constraintObligation) bool {
	if parts := o.contract.Components(); len(parts) > 1 {
		for _, contract := range parts {
			part := o
			part.contract = contract
			if !c.satisfiesConstraint(actual, part) {
				return false
			}
		}
		return true
	}
	if actual.Kind() == types.Dynamic {
		if actual.DynamicContract().Includes(o.contract) {
			c.result.Analysis.ConstraintWitnesses = append(c.result.Analysis.ConstraintWitnesses, semantic.ConstraintWitness{Span: o.span, Argument: actual, Contract: o.contract})
			return true
		}
		c.errorAt(o.span, "%s does not satisfy interface %s", Display(actual), o.contract.Name())
		return false
	}
	if actual.Kind() == types.Variable {
		if c.solver.IsRigid(actual.ID()) && actual.Constraint().Includes(o.contract) {
			c.result.Analysis.ConstraintWitnesses = append(c.result.Analysis.ConstraintWitnesses, semantic.ConstraintWitness{Span: o.span, Argument: actual, Contract: o.contract})
			return true
		}
		c.errorAt(o.span, "cannot infer a type satisfying interface %s; provide a concrete type or compatible constraint", o.contract.Name())
		return false
	}
	if types.IntrinsicReceiver(actual) {
		return c.satisfiesIntrinsic(actual, o)
	}
	return c.satisfiesNominal(actual, o)
}

func (c *checker) satisfiesNominal(actual *types.Type, o constraintObligation) bool {
	if actual.NominalIdentity() == "" {
		c.errorAt(o.span, "%s does not satisfy interface %s: requires nominal method implementations", Display(actual), o.contract.Name())
		return false
	}
	for _, impl := range o.impls {
		if impl.contract.ID() != o.contract.ID() {
			continue
		}
		if _, matches := types.ReceiverArguments(impl.receiver, actual); !matches {
			continue
		}
		if !c.checkReceiverConditions(impl.receiver, actual, o) {
			return false
		}
		c.result.Analysis.ConstraintWitnesses = append(c.result.Analysis.ConstraintWitnesses, semantic.ConstraintWitness{Span: o.span, Argument: actual, Contract: o.contract, Methods: maps.Clone(impl.methods), ImportedMethods: maps.Clone(impl.importedMethods)})
		return true
	}
	return c.satisfiesImported(actual, o)
}

func (c *checker) satisfiesImported(actual *types.Type, o constraintObligation) bool {
	if impl, ok := findImportedImpl(o.moduleImports, actual, o.contract.ID()); ok {
		if !c.checkReceiverConditions(impl.Receiver, actual, o) {
			return false
		}
		foreign := make(map[string]types.ModuleMethod)
		for _, required := range o.contract.Methods() {
			method, found := findImportedMethod(o.moduleImports, actual, required.Name)
			if !found || !types.Equal(types.ModuleBoundMethod(method, actual), required.Signature) {
				c.errorAt(o.span, "invalid imported implementation of %s", o.contract.Name())
				return false
			}
			foreign[required.Name] = method
		}
		c.result.Analysis.ConstraintWitnesses = append(c.result.Analysis.ConstraintWitnesses, semantic.ConstraintWitness{Span: o.span, Argument: actual, Contract: o.contract, ImportedMethods: foreign})
		return true
	}

	c.errorAt(o.span, "%s does not satisfy interface %s: missing explicit impl", Display(actual), o.contract.Name())
	return false
}

func (c *checker) satisfiesIntrinsic(actual *types.Type, o constraintObligation) bool {
	if _, local := o.impls[implKey{actual.ID(), o.contract.ID()}]; !local {
		if _, imported := findImportedImpl(o.moduleImports, actual, o.contract.ID()); !imported {
			c.errorAt(o.span, "%s does not satisfy interface %s: missing explicit impl", Display(actual), o.contract.Name())
			return false
		}
	}
	c.result.Analysis.ConstraintWitnesses = append(c.result.Analysis.ConstraintWitnesses,
		semantic.ConstraintWitness{Span: o.span, Argument: actual, Contract: o.contract})
	return true
}

func (c *checker) constrainedMethodCall(node *ast.CallExpression, field *ast.FieldExpression, receiver *types.Type, contract *types.Interface, ret *returns) *types.Type {
	fn, ok := contract.Method(field.Name.Literal)
	if !ok {
		c.errorAt(field.Name.Span, "interface %s has no method %s", contract.Name(), field.Name.Literal)
		return nil
	}
	c.note(field, fn)
	c.result.Analysis.ConstraintCalls[node] = contract
	result := c.callFunction(node, fn, ret)
	c.result.callSignatures[node] = functionType(append([]types.Parameter{{Type: receiver}}, fn.Parameters()...), fn.Arguments()[0])
	return result
}
