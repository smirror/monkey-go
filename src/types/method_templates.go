package types

import (
	"strconv"
	"strings"
)

// ReceiverPatternVariables accepts a finite constructor pattern with each
// free receiver binder returned once in order of first occurrence. Only argument structure is
// traversed, not nominal fields/variants (which may be recursive).
// Open unions and callable/quantified patterns are deliberately excluded.
func ReceiverPatternVariables(receiver *Type) ([]*Type, bool) {
	if receiver.Kind() == Invalid || receiver.NominalIdentity() == "" {
		return nil, false
	}
	var vars []*Type
	seen := make(map[ID]bool)
	var visit func(*Type) bool
	visit = func(t *Type) bool {
		if t.Kind() == Invalid {
			return false
		}
		if Concrete(t) {
			return true
		}
		if t.Kind() == Variable {
			if seen[t.ID()] {
				return true
			}
			seen[t.ID()] = true
			vars = append(vars, t)
			return true
		}
		if !receiverPatternConstructor(t) {
			return false
		}
		for _, arg := range t.args {
			if !visit(arg) {
				return false
			}
		}
		return true
	}
	for _, arg := range receiver.args {
		if !visit(arg) {
			return nil, false
		}
	}
	return vars, true
}

func receiverPatternConstructor(t *Type) bool {
	switch t.Kind() {
	case Struct, Enum:
		return t.NominalIdentity() != "" && !t.IsModuleNamespace() && len(t.args) > 0
	case Array, Iterator, Stream, Matrix, Tensor, HashMap, Option, Result, Tuple:
		return true
	default:
		return false
	}
}

// MethodReceiverKey numbers open binders in first-occurrence order and
// length-delimits all constructor/closed type identities. Bounds alone
// never distinguish receiver patterns.
func MethodReceiverKey(receiver *Type) ID {
	if Concrete(receiver) || receiver.NominalIdentity() == "" {
		return receiver.ID()
	}
	var key strings.Builder
	binders := make(map[ID]int)
	var encode func(*Type)
	field := func(s string) { key.WriteString(strconv.Itoa(len(s))); key.WriteByte(':'); key.WriteString(s) }
	encode = func(t *Type) {
		if t.Kind() == Variable {
			if binders[t.ID()] == 0 {
				binders[t.ID()] = len(binders) + 1
			}
			key.WriteByte('*')
			field(strconv.Itoa(binders[t.ID()]))
			return
		}
		if Concrete(t) {
			key.WriteByte('c')
			field(string(t.ID()))
			return
		}
		key.WriteByte('p')
		field(strconv.Itoa(int(t.Kind())))
		field(string(t.NominalIdentity()))
		if t.fixedTensorRank {
			field("rank=" + strconv.Itoa(t.tensorRank))
		}
		field(strconv.Itoa(len(t.args)))
		for _, arg := range t.args {
			encode(arg)
		}
	}
	encode(receiver)
	return ID("receiver-pattern:" + key.String())
}

func samePatternHead(a, b *Type) bool {
	return a.Kind() == b.Kind() && a.NominalIdentity() == b.NominalIdentity() && len(a.args) == len(b.args) && sameTensorRank(a, b)
}

// Check whether there is a finite common instance. The two declarations
// have independent variables, even when the same template is passed twice.
// Bounds cannot establish disjointness. Unknown open forms are conservative.
func ReceiverTemplatesOverlap(a, b *Type) bool {
	if a.NominalIdentity() == "" || a.NominalIdentity() != b.NominalIdentity() {
		return false
	}
	if Concrete(a) && Concrete(b) {
		return Equal(a, b)
	}
	if _, ok := ReceiverPatternVariables(a); !ok {
		return true
	}
	vars, ok := ReceiverPatternVariables(b)
	if !ok {
		return true
	}
	fresh := make(map[ID]*Type, len(vars))
	for _, v := range vars {
		fresh[v.ID()] = FreshArgument(v)
	}
	var solver Solver
	return solver.Unify(a, Substitute(b, fresh)) == nil
}

// ReceiverArguments matches a template one-way: an actual rigid variable
// cannot promise a particular constructor. A closed template requires
// exact identity. Matching never unifies or mutates caller type variables.
func ReceiverArguments(template, actual *Type) (map[ID]*Type, bool) {
	out := make(map[ID]*Type)
	if Concrete(template) {
		return out, Equal(template, actual)
	}
	if template.NominalIdentity() == "" || template.NominalIdentity() != actual.NominalIdentity() {
		return nil, false
	}
	if _, ok := ReceiverPatternVariables(template); !ok {
		return nil, false
	}
	if !matchReceiverPattern(template, actual, out) {
		return nil, false
	}
	return out, true
}
func matchReceiverPattern(pattern, actual *Type, out map[ID]*Type) bool {
	if actual.Kind() == Invalid {
		return false
	}
	if Concrete(pattern) {
		return Equal(pattern, actual)
	}
	if pattern.Kind() == Variable {
		if previous := out[pattern.ID()]; previous != nil {
			return Equal(previous, actual)
		}
		out[pattern.ID()] = actual
		return true
	}
	if !receiverPatternConstructor(pattern) || !samePatternHead(pattern, actual) {
		return false
	}
	for i, arg := range pattern.args {
		if !matchReceiverPattern(arg, actual.args[i], out) {
			return false
		}
	}
	return true
}

// MethodReceiver returns the full template's first value parameter.
func MethodReceiver(fn *Type) *Type {
	if fn.Kind() == Quantified {
		fn = fn.Arguments()[0]
	}
	if fn.Kind() != Function || len(fn.params) == 0 {
		return nil
	}
	return fn.params[0].Type
}

// BindReceiverOnly specializes all receiver binders. Interface requirements
// are closed monomorphic signatures, so method-specific binders cannot
// remain when using a method as an implementation witness.
func BindReceiverOnly(fn, receiver *Type) *Type {
	if fn.Kind() != Quantified {
		return fn
	}
	body := fn.args[0]
	sub, ok := ReceiverArguments(MethodReceiver(fn), receiver)
	if !ok || len(sub) != len(fn.bound) {
		return nil
	}
	for _, v := range fn.bound {
		if sub[v.ID()] == nil {
			return nil
		}
	}
	return Substitute(body, sub)
}

// ReceiverCondition is a substituted premise of a receiver template.
type ReceiverCondition struct {
	Argument *Type
	Contract *Interface
}

// ReceiverConditions does not prove a bound; it instantiates the declared
// premises. The checker proves them against its visible explicit impls.
// Closed receiver declarations have no receiver variables.
func ReceiverConditions(template, actual *Type) ([]ReceiverCondition, bool) {
	if template == nil || actual == nil {
		return nil, false
	}
	sub, ok := ReceiverArguments(template, actual)
	if !ok {
		return nil, false
	}
	if Concrete(template) {
		return nil, true
	}
	var out []ReceiverCondition
	vars, ok := ReceiverPatternVariables(template)
	if !ok {
		return nil, false
	}
	for _, v := range vars {
		if bound := v.Constraint(); bound != nil {
			out = append(out, ReceiverCondition{Argument: sub[v.ID()], Contract: bound})
		}
	}
	return out, true
}

// ReceiverConditionsCompatible checks the declared bounds of an open
// exported impl witness. Concrete premises have already been checked by
// its defining module; a rigid variable cannot promise a stronger bound
// than the exported impl's own condition.
func ReceiverConditionsCompatible(template, actual *Type) bool {
	conditions, ok := ReceiverConditions(template, actual)
	if !ok {
		return false
	}
	for _, condition := range conditions {
		if condition.Argument.Kind() == Variable && !condition.Argument.Constraint().Includes(condition.Contract) {
			return false
		}
	}
	return true
}

// MatchesBoundMethod compares a full method signature with a requirement
// that omits its eager receiver. The callable includes each evaluation mode.
func MatchesBoundMethod(signature, required, receiver *Type) bool {
	if signature.Kind() != Function || required.Kind() != Function {
		return false
	}
	full, want := signature.params, required.params
	if len(full) != len(want)+1 || full[0].ByName || !Equal(full[0].Type, receiver) {
		return false
	}
	for i, p := range want {
		q := full[i+1]
		if p.ByName != q.ByName || !Equal(p.Type, q.Type) {
			return false
		}
	}
	return Equal(signature.args[0], required.args[0])
}
