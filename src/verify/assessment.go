package verify

import (
	"context"
	"fmt"
	"os/exec"

	"monkey-go/src/typecheck"
)

// Assessment is deliberately stricter than proving an implication. A proof
// over an empty input domain is not evidence for a proposed implementation.
type Assessment struct {
	Status         Status
	Detail         string
	Counterexample string
	Inputs         []Input
}

const (
	NoContract   Status = "no-contract"
	Inconsistent Status = "inconsistent"
	Unsupported  Status = "unsupported"
	Timeout      Status = "timeout"
	Unavailable  Status = "solver-unavailable"
)

// Assess checks a single, fully analyzed program using the same proof query
// as verify, then independently checks that the precondition has a witness.
func Assess(ctx context.Context, checked *typecheck.Result, opts Options) Assessment {
	if ctx.Err() != nil {
		return interrupted(ctx)
	}
	domain, present, err := contractDomain(checked, opts)
	if err != nil {
		return Assessment{Status: Unsupported, Detail: err.Error()}
	}
	if !present {
		return Assessment{Status: NoContract, Detail: "requires a postcondition"}
	}
	q, err := Build(checked, opts)
	if err != nil {
		return Assessment{Status: Unsupported, Detail: err.Error()}
	}
	return assessObligations(ctx, q, domain)
}

func assessObligations(ctx context.Context, q Query, domain *Query) Assessment {
	if _, err := exec.LookPath("z3"); err != nil {
		return Assessment{Status: Unavailable, Detail: err.Error()}
	}
	result := assessQuery(ctx, q)
	if result.Status != Verified || domain == nil {
		return result
	}
	return assessDomain(ctx, *domain)
}

func contractDomain(checked *typecheck.Result, opts Options) (*Query, bool, error) {
	e, err := newEncoder(checked, opts, nil)
	if err != nil {
		return nil, false, err
	}
	target, err := e.lookup(opts.Function)
	if err != nil {
		return nil, false, err
	}
	if target.clause(true) == nil && opts.Ensures == "" {
		return nil, false, nil
	}
	return e.inputDomain(opts)
}

func (e *encoder) inputDomain(opts Options) (*Query, bool, error) {
	fn, args, err := e.probeTarget(opts, false)
	if err != nil {
		return nil, false, err
	}
	if fn.node == nil {
		return nil, true, nil
	}
	pred, err := e.predicate(fn, args)
	if err != nil {
		return nil, false, err
	}
	q := e.query(all(pred.safe, pred.value), nil)
	return &q, true, nil
}

func assessDomain(ctx context.Context, q Query) Assessment {
	result := assessQuery(ctx, q)
	// SAT for the domain query means a legal input exists, not a bug.
	switch result.Status {
	case Failed:
		return Assessment{Status: Verified}
	case Verified:
		return Assessment{Status: Inconsistent, Detail: "empty precondition domain"}
	default:
		return result
	}
}

func assessQuery(ctx context.Context, q Query) Assessment {
	result, err := Solve(ctx, q)
	if ctx.Err() != nil {
		return interrupted(ctx)
	}
	if err != nil {
		return Assessment{Status: Unknown, Detail: err.Error()}
	}
	return Assessment{Status: result.Status, Counterexample: result.Counterexample, Inputs: q.Inputs}
}

func interrupted(ctx context.Context) Assessment {
	return Assessment{Status: Timeout, Detail: fmt.Sprint(ctx.Err())}
}
