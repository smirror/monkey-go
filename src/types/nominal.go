package types

import (
	"fmt"
	"slices"
)

// Nominal describes an immutable, nonrecursive generic declaration.
// An application is invariant in every argument, including unused (phantom)
// arguments. Field and variant types are substituted simultaneously.
type Nominal struct {
	id ID
	kind Kind
	name string
	parameters []*Type
	fields []Field
	variants []Variant
}

func NewGenericStruct(name string, params []*Type, fields []Field) (*Nominal, error) {
	bound, err := nominalParameters(name, params)
	if err != nil { return nil, err }
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if field.Name == "" || seen[field.Name] {
			return nil, fmt.Errorf("duplicate or empty struct field %s", field.Name)
		}
		if !availableQuantified(field.Type, bound) {
			return nil, fmt.Errorf("field %s must use supported types and declared parameters", field.Name)
		}
		seen[field.Name] = true
	}
	return &Nominal{id: ID(fmt.Sprintf("struct#%d:%s", nextStruct.Add(1), name)),
		kind: Struct, name: name, parameters: slices.Clone(params), fields: slices.Clone(fields)}, nil
}

func NewGenericEnum(name string, params []*Type, variants []Variant) (*Nominal, error) {
	bound, err := nominalParameters(name, params)
	if err != nil { return nil, err }
	if len(variants) == 0 { return nil, fmt.Errorf("enum requires at least one variant") }
	seen := make(map[string]bool, len(variants))
	for _, variant := range variants {
		if variant.Name == "" || seen[variant.Name] {
			return nil, fmt.Errorf("duplicate or empty enum variant %s", variant.Name)
		}
		for _, payload := range variant.Payload {
			if !availableQuantified(payload, bound) {
				return nil, fmt.Errorf("variant %s must use supported types and declared parameters", variant.Name)
			}
		}
		seen[variant.Name] = true
	}
	return &Nominal{id: ID(fmt.Sprintf("enum#%d:%s", nextEnum.Add(1), name)),
		kind: Enum, name: name, parameters: slices.Clone(params), variants: cloneVariants(variants)}, nil
}

func nominalParameters(name string, params []*Type) (map[ID]bool, error) {
	if name == "" || len(params) == 0 {
		return nil, fmt.Errorf("generic declaration requires a name and type parameters")
	}
	bound := make(map[ID]bool, len(params))
	for _, p := range params {
		if p.Kind() != Variable || bound[p.ID()] || p.Constraint() != nil {
			return nil, fmt.Errorf("invalid or constrained nominal type parameter")
		}
		bound[p.ID()] = true
	}
	return bound, nil
}

func (n *Nominal) Arity() int { return len(n.parameters) }
func (n *Nominal) Kind() Kind { return n.kind }

// Matches compares declaration identity, not names or instantiated fields.
func (n *Nominal) Matches(t *Type) bool {
	return t != nil && t.nominal != nil && t.nominal.id == n.id
}

func (n *Nominal) Apply(args ...*Type) (*Type, error) {
	if len(args) != len(n.parameters) || !validTypes(args) {
		return nil, fmt.Errorf("invalid type arguments for %s: expected %d", n.name, len(n.parameters))
	}
	// Variables are permitted in annotations/inference. Concrete runtime
	// applications must be closed at their use sites.
	return n.instantiate(args), nil
}

// Avoid rebuilding fields/payloads on unchanged substitutions or solver passes.
func (t *Type) reapplyNominal(args []*Type) *Type {
	if slices.EqualFunc(t.args, args, Equal) { return t }
	return t.nominal.instantiate(args)
}

// Reconstruct only from already validated arity and arguments. Substitution
// and solver resolution share this path so a family retains its identity.
func (n *Nominal) instantiate(args []*Type) *Type {
	replacements := make(map[ID]*Type, len(args))
	for i, p := range n.parameters { replacements[p.ID()] = args[i] }
	t := &Type{kind: n.kind, id: ID(string(n.id)+"<"+typeList(args)+">"),
		nominal: n, structName: n.name, args: slices.Clone(args)}
	if n.kind == Struct {
		t.fields = make([]Field, len(n.fields))
		for i, field := range n.fields {
			t.fields[i] = Field{Name: field.Name, Type: Substitute(field.Type, replacements)}
		}
	} else {
		t.variants = cloneVariants(n.variants)
		for i := range t.variants {
			for j, payload := range t.variants[i].Payload {
				t.variants[i].Payload[j] = Substitute(payload, replacements)
			}
		}
	}
	return t
}


// NominalIdentity returns the declaration identity, not an application ID.
func (t *Type) NominalIdentity() ID {
	if t.Kind()==Defined {return t.ID()}
	if t.Kind()!=Struct && t.Kind()!=Enum {return ""}
	if t.nominal!=nil {return t.nominal.id}
	return t.ID()
}

func (n *Nominal) ID() ID {return n.id}
