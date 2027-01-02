package jit

import (
	"fmt"
	"testing"
)

func (d distribution) validate(cases []scalarCase) error {
	if len(cases) == 0 || len(d.Checks) != 2*len(cases) {
		return fmt.Errorf("incomplete candidate set: %d checks for %d programs", len(d.Checks), len(cases))
	}
	for i, tc := range cases {
		for j, level := range []string{"O0", "opt-O2"} {
			if err := d.Checks[2*i+j].validate(tc, level); err != nil {
				return fmt.Errorf("%s/%s: %w", tc.ID, level, err)
			}
		}
	}
	return nil
}

func (c finalCheck) validate(tc scalarCase, level string) error {
	if c.Case != tc || c.Level != level {
		return fmt.Errorf("unexpected candidate %s/%s", c.Case.ID, c.Level)
	}
	for _, o := range []observation{c.Interpreter, c.VM, c.Final} {
		if o.missing() || o != tc.Want {
			return fmt.Errorf("got %+v, want %+v", o, tc.Want)
		}
	}
	if len(c.SHA256) != 64 || len(c.SourceMap) == 0 {
		return fmt.Errorf("incomplete hash or source map")
	}
	return nil
}

func TestDistributionGate(t *testing.T) {
	tc := contractCases[0]
	cases := []scalarCase{tc}
	c := finalCheck{Case: tc, Level: "O0", Interpreter: tc.Want, VM: tc.Want, Final: tc.Want, SourceMap: map[int]string{0: "jit.mk:1:1"}, SHA256: fmt.Sprintf("%064x", 1)}
	d := distribution{Checks: []finalCheck{c, c}}
	d.Checks[1].Level = "opt-O2"
	if err := d.validate(cases); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*finalCheck){
		func(c *finalCheck) { c.Final.Value = "wrong" },
		func(c *finalCheck) { c.VM = observation{} },
		func(c *finalCheck) { c.Level = "opt-O2" },
		func(c *finalCheck) { c.SHA256 = "" },
		func(c *finalCheck) { c.SourceMap = nil },
	} {
		d.Checks[0] = c
		edit(&d.Checks[0])
		if d.validate(cases) == nil {
			t.Fatalf("accepted invalid evidence: %+v", d.Checks[0])
		}
	}
	d.Checks = d.Checks[1:]
	if d.validate(cases) == nil {
		t.Fatal("accepted filtered suite")
	}
}
