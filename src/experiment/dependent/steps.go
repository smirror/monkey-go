package dependent

import (
	"fmt"
	"strconv"
	"strings"
)

// Literal introduces Vec(len(elements)); the caller cannot supply its index.
type Literal []int64

func (xs Literal) check(s *scope) (value, error) {
	items := make([]string, len(xs))
	for i, x := range xs {
		items[i] = strconv.FormatInt(x, 10)
	}
	fmt.Fprintf(s.out, "let %s: Array<i64> = [%s];\n", s.name(), strings.Join(items, ", "))
	return value{ref: s.name(), length: normal{offset: int64(len(xs))}}, nil
}

// PushFold iterates over a vector, pushing each element onto the accumulator.
// Invariant(a,i) is its proposed length after i iterations starting at length a.
// Check both obligations for arbitrary a by induction, not by sampling lengths.
type PushFold struct {
	Initial, Over int
	Invariant     Index
}

func (j PushFold) proveInvariant() error {
	// F(a,0) = a
	zero := side{expr: j.Invariant, params: []normal{{}}}
	if err := induction(zero, side{expr: Var(0)}); err != nil {
		return fmt.Errorf("initial length: %w", err)
	}
	// F(a,S i) = S(F(a,i)) for a fresh i, because push adds one.
	next := side{expr: j.Invariant, params: []normal{{base: "i", offset: 1}}}
	pushed := side{expr: j.Invariant, params: []normal{{base: "i"}}, succ: true}
	if err := induction(next, pushed); err != nil {
		return fmt.Errorf("push length: %w", err)
	}
	return nil
}

func (j PushFold) check(s *scope) (value, error) {
	x, err := s.vector(j.Initial)
	if err != nil {
		return value{}, err
	}
	y, err := s.vector(j.Over)
	if err != nil {
		return value{}, err
	}
	if err := j.proveInvariant(); err != nil {
		return value{}, err
	}
	n, err := j.Invariant.normalize([]normal{x.length, y.length})
	if err != nil {
		return value{}, err
	}
	name := s.name()
	fmt.Fprintf(s.out, "let mut %s = %s;\nfor item in %s { %s = %s.push(item); };\n", name, x.ref, y.ref, name, name)
	return value{ref: name, length: n}, nil
}

// Positive has a fresh opaque length, even on literals. Only the erased
// program inspects elements. The loop accumulator is never mutated again.
type Positive struct{ Input int }

func (p Positive) check(s *scope) (value, error) {
	x, err := s.vector(p.Input)
	if err != nil {
		return value{}, err
	}
	name := s.name()
	fmt.Fprintf(s.out, "let mut %s: Array<i64> = [];\nfor item in %s { if item > 0 { %s = %s.push(item); } };\n", name, x.ref, name, name)
	return value{ref: name, length: normal{base: "len" + name}}, nil
}

// Pack constructs (len(Measure), Payload). The two slots need not be the
// same. Length binds the witness after all currently visible Nats.
type Pack struct {
	Measure, Payload int
	Length           Index
}

func (p Pack) check(s *scope) (value, error) {
	x, err := s.vector(p.Measure)
	if err != nil {
		return value{}, err
	}
	y, err := s.vector(p.Payload)
	if err != nil {
		return value{}, err
	}
	if err := p.Length.expect(append(s.nats, x.length), y.length); err != nil {
		return value{}, err
	}
	fmt.Fprintf(s.out, "let %s = (%s.len(), %s);\n", s.name(), x.ref, y.ref)
	return value{ref: s.name(), length: y.length, witness: &x.length}, nil
}

// Open binds the witness at the next Nat position in this block and
// projects the second component with its instantiated length.
type Open struct{ Pair int }

func (p Open) check(s *scope) (value, error) {
	pair, err := s.slot(p.Pair)
	if err != nil {
		return value{}, err
	}
	if pair.witness == nil {
		return value{}, fmt.Errorf("expected Sigma, got Vec")
	}
	s.nats = append(s.nats, *pair.witness)
	return value{ref: pair.ref + "[1]", length: pair.length}, nil
}

// Rewrite transports Vec(Left(At)) to Vec(Right(At)). It binds an alias
// in the checker, not even a copy instruction in the erased program.
type Rewrite struct {
	Input int
	Proof Lemma
	At    Index
}

func (r Rewrite) check(s *scope) (value, error) {
	v, err := s.vector(r.Input)
	if err != nil {
		return value{}, err
	}
	if err := r.Proof.prove(); err != nil {
		return value{}, err
	}
	at, err := r.At.normalize(s.nats)
	if err != nil {
		return value{}, err
	}
	if err := r.Proof.Left.expect([]normal{at}, v.length); err != nil {
		return value{}, err
	}
	v.length, err = r.Proof.Right.normalize([]normal{at})
	return v, err
}
