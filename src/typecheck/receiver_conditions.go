package typecheck

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Reusing a method as an impl witness must prove its receiver conditions
// under the impl's own declared parameters (or existing concrete impls).
// Snapshot the declarations now, before registering the new conformance.
// This prevents an unbounded impl from laundering a conditional method.
func (c *checker) addReceiverObligations(template, actual *types.Type, span token.Span) bool {
	conditions, ok := types.ReceiverConditions(template, actual)
	if !ok {
		c.errorAt(span, "implementation method receiver does not match")
		return false
	}
	for _, condition := range conditions {
		c.obligations = append(c.obligations, constraintObligation{
			argument: condition.Argument, contract: condition.Contract, span: span,
			impls: c.impls, moduleImports: c.moduleImports,
		})
	}
	return true
}

// The selected conformance is usable only if each substituted receiver
// bound is proven in the same declaration-order snapshot. For a concrete
// family application the premises are strict type-argument subterms;
// for rigid variables the existing explicit contract is the only proof.
func (c *checker) checkReceiverConditions(template, actual *types.Type, o constraintObligation) bool {
	conditions, ok := types.ReceiverConditions(template, actual)
	if !ok {
		c.errorAt(o.span, "invalid receiver template for interface %s", o.contract.Name())
		return false
	}
	for _, condition := range conditions {
		premise := o
		premise.argument = condition.Argument
		premise.contract = condition.Contract
		if !c.satisfiesConstraint(c.solver.Resolve(premise.argument), premise) {
			return false
		}
	}
	return true
}
