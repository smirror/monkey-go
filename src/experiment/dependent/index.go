// Package dependent is an isolated, first-order length calculus. It emits
// ordinary Monkey, and is not imported by either language frontend.
package dependent

import (
	"fmt"
	"math"
	"strconv"
)

// Index is an immutable finite tree. Variables are zero-based Nat binder
// positions, not source names. There is no evaluator for host or Monkey code.
type Index struct {
	op          string
	n           int64
	left, right *Index
}

func Nat(n int64) Index    { return Index{op: "nat", n: n} }
func Var(i int) Index      { return Index{op: "var", n: int64(i)} }
func Add(x, y Index) Index { return Index{op: "add", left: &x, right: &y} }

// Apply represents a proposed call in an index. Even a structurally terminating
// user function might trap; only the intrinsic Add above has reduction rules.
func Apply(name string, arg Index) Index { return Index{op: "call " + name, left: &arg} }

// A normal form is S^offset(base), where base is zero (empty), a rigid
// variable, or addition stuck on a rigid left operand.
type normal struct {
	offset int64
	base   string
}

func (n normal) String() string {
	if n.base == "" {
		return strconv.FormatInt(n.offset, 10)
	}
	if n.offset == 0 {
		return n.base
	}
	return fmt.Sprintf("S^%d(%s)", n.offset, n.base)
}

func plus(x, y normal) (normal, error) {
	// (S x) + y = S (x + y). Do not iterate once per successor.
	if x.base != "" {
		if len(x.base)+len(y.base) > 4096 {
			return normal{}, fmt.Errorf("index too large")
		}
		return normal{x.offset, fmt.Sprintf("(%s+%s)", x.base, y)}, nil
	}
	if x.offset > math.MaxInt64-y.offset {
		return normal{}, fmt.Errorf("length overflow")
	}
	return normal{x.offset + y.offset, y.base}, nil
}

func (i Index) normalize(env []normal) (normal, error) {
	fuel := 4096
	return i.reduce(env, &fuel)
}

func (i Index) reduce(env []normal, fuel *int) (normal, error) {
	*fuel--
	if *fuel < 0 {
		return normal{}, fmt.Errorf("index too large")
	}
	switch i.op {
	case "nat":
		if i.n < 0 {
			return normal{}, fmt.Errorf("negative length")
		}
		return normal{offset: i.n}, nil
	case "var":
		if i.n < 0 || i.n >= int64(len(env)) {
			return normal{}, fmt.Errorf("unbound Nat %d", i.n)
		}
		return env[i.n], nil
	case "add":
		return i.sum(env, fuel)
	default:
		return normal{}, fmt.Errorf("not a total index primitive: %q", i.op)
	}
}

func (i Index) sum(env []normal, fuel *int) (normal, error) {
	x, err := i.left.reduce(env, fuel)
	if err != nil {
		return normal{}, err
	}
	y, err := i.right.reduce(env, fuel)
	if err != nil {
		return normal{}, err
	}
	return plus(x, y)
}

// Lemma proposes forall k:Nat. Left(k) = Right(k). The only proof tactic is
// induction with refl at zero and congruence of successor on the IH. Neither
// endpoint nor an assertion by the caller is trusted.
type Lemma struct{ Left, Right Index }

func (l Lemma) prove() error {
	return induction(side{expr: l.Left}, side{expr: l.Right})
}

// A goal may also have rigid parameters (after the induction variable)
// and a successor introduced by push, outside the index expression.
type side struct {
	expr   Index
	params []normal
	succ   bool
}

func (f side) at(k normal) (normal, error) {
	v, err := f.expr.normalize(append([]normal{k}, f.params...))
	if err != nil || !f.succ {
		return v, err
	}
	return plus(normal{offset: 1}, v)
}

func induction(lhs, rhs side) error {
	left, err := lhs.at(normal{})
	if err != nil {
		return err
	}
	right, err := rhs.at(normal{})
	if err != nil {
		return err
	}
	if left != right {
		return fmt.Errorf("induction base: %s != %s", left, right)
	}
	if err := successorStep(lhs); err != nil {
		return err
	}
	return successorStep(rhs)
}

// Check F(S k) = S(F k) definitionally at a fresh, arbitrary k.
func successorStep(f side) error {
	atK, err := f.at(normal{base: "k"})
	if err != nil {
		return err
	}
	want, err := plus(normal{offset: 1}, atK)
	if err != nil {
		return err
	}
	got, err := f.at(normal{offset: 1, base: "k"})
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("induction step: %s != %s", got, want)
	}
	return nil
}
