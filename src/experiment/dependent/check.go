package dependent

import (
	"fmt"
	"slices"
	"strings"
)

// Pi binds Binders Nats, then one Vec per input index. A Sigma result
// binds one additional Nat at position Binders in its payload length.
type Pi struct {
	Binders int
	Inputs  []Index
	Result  Family
	Body    Block
}

type Family struct {
	Sigma  bool
	Length Index
}

// Each step adds a slot after the inputs, starting at zero. A call may only
// reference an earlier definition. The entry block has no inputs or binders.
type Block struct {
	Steps  []Step
	Return int
}

type Step interface{ check(*scope) (value, error) }

type value struct {
	ref     string
	length  normal
	witness *normal // non-nil only for a dependent pair
}

type scope struct {
	defs  []Pi
	nats  []normal
	slots []value
	out   *strings.Builder
}

// Erase checks definitions at rigid variables, even unused definitions.
// No source is returned if any check fails.
func Erase(defs []Pi, entry Block) (string, error) {
	var out strings.Builder
	for i, fn := range defs {
		s := scope{defs: defs[:i], out: &out}
		if err := s.define(fn); err != nil {
			return "", fmt.Errorf("function %d: %w", i, err)
		}
	}
	s := scope{defs: defs, out: &out}
	v, err := s.block(entry)
	if err != nil {
		return "", err
	}
	out.WriteString(v.ref)
	return out.String(), nil
}

func (s *scope) define(fn Pi) error {
	if fn.Binders < 0 || fn.Binders > 64 {
		return fmt.Errorf("invalid Nat binder count")
	}
	for i := range fn.Binders {
		s.nats = append(s.nats, normal{base: fmt.Sprintf("n%d", i)})
	}
	var params []string
	for i, input := range fn.Inputs {
		length, err := input.normalize(s.nats)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("v%d", i)
		s.slots = append(s.slots, value{ref: name, length: length})
		params = append(params, name+": Array<i64>")
	}
	result := "Array<i64>"
	if fn.Result.Sigma {
		result = "Tuple<i64, Array<i64>>"
	}
	fmt.Fprintf(s.out, "fn f%d(%s) -> %s {\n", len(s.defs), strings.Join(params, ", "), result)
	v, err := s.block(fn.Body)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.out, "%s\n}\n", v.ref)
	// A witness introduced by Open cannot escape through the signature.
	return fn.Result.check(s.nats[:fn.Binders], v)
}

func (r Family) check(env []normal, v value) error {
	if r.Sigma != (v.witness != nil) {
		return fmt.Errorf("expected different result form (Sigma vs Vec)")
	}
	if r.Sigma {
		env = append(env, *v.witness)
	}
	return r.Length.expect(env, v.length)
}

func (i Index) expect(env []normal, got normal) error {
	want, err := i.normalize(env)
	if err != nil {
		return err
	}
	if want != got {
		return fmt.Errorf("length mismatch: expected %s, got %s", want, got)
	}
	return nil
}

func (s *scope) block(b Block) (value, error) {
	for _, step := range b.Steps {
		if step == nil {
			return value{}, fmt.Errorf("missing step")
		}
		v, err := step.check(s)
		if err != nil {
			return value{}, fmt.Errorf("slot %d: %w", len(s.slots), err)
		}
		s.slots = append(s.slots, v)
	}
	return s.slot(b.Return)
}

func (s *scope) slot(i int) (value, error) {
	if i < 0 || i >= len(s.slots) {
		return value{}, fmt.Errorf("unbound slot %d", i)
	}
	return s.slots[i], nil
}

func (s *scope) vector(i int) (value, error) {
	v, err := s.slot(i)
	if v.witness != nil {
		return value{}, fmt.Errorf("expected Vec, got Sigma")
	}
	return v, err
}

// Call instantiates all Nat binders simultaneously. Omitting Indices asks
// for first-order inference from bare variables only; no arithmetic search.
type Call struct {
	Function int
	Args     []int
	Indices  []Index
}

func (c Call) check(s *scope) (value, error) {
	if c.Function < 0 || c.Function >= len(s.defs) {
		return value{}, fmt.Errorf("unknown function %d", c.Function)
	}
	fn := s.defs[c.Function]
	if len(c.Args) != len(fn.Inputs) {
		return value{}, fmt.Errorf("wrong vector arity")
	}
	args := make([]value, len(c.Args))
	for i, slot := range c.Args {
		v, err := s.vector(slot)
		if err != nil {
			return value{}, err
		}
		args[i] = v
	}
	env, err := c.instantiate(fn, s.nats, args)
	if err != nil {
		return value{}, err
	}
	return s.emitCall(c.Function, args, env)
}

func (c Call) instantiate(fn Pi, outer []normal, args []value) ([]normal, error) {
	if c.Indices == nil {
		return infer(fn, args)
	}
	if len(c.Indices) != fn.Binders {
		return nil, fmt.Errorf("wrong Nat arity")
	}
	env := make([]normal, fn.Binders)
	for i, idx := range c.Indices {
		n, err := idx.normalize(outer)
		if err != nil {
			return nil, err
		}
		env[i] = n
	}
	return env, nil
}

func infer(fn Pi, args []value) ([]normal, error) {
	// All input indices have already been scope checked in define.
	env := make([]normal, fn.Binders)
	seen := make([]bool, fn.Binders)
	for i, input := range fn.Inputs {
		if input.op != "var" {
			continue
		}
		env[input.n] = args[i].length
		seen[input.n] = true
	}
	if missing := slices.Index(seen, false); missing >= 0 {
		return nil, fmt.Errorf("cannot infer Nat %d", missing)
	}
	return env, nil
}

func (s *scope) emitCall(id int, args []value, env []normal) (value, error) {
	fn := s.defs[id]
	var refs []string
	for i, arg := range args {
		if err := fn.Inputs[i].expect(env, arg.length); err != nil {
			return value{}, err
		}
		refs = append(refs, arg.ref)
	}
	v := value{ref: s.name()}
	if fn.Result.Sigma {
		// Open each package at a fresh rigid witness, not the input length.
		v.witness = &normal{base: "fst" + v.ref}
		env = append(env, *v.witness)
	}
	length, err := fn.Result.Length.normalize(env)
	if err != nil {
		return value{}, err
	}
	v.length = length
	fmt.Fprintf(s.out, "let %s = f%d(%s);\n", v.ref, id, strings.Join(refs, ", "))
	return v, nil
}

func (s *scope) name() string { return fmt.Sprintf("v%d", len(s.slots)) }
