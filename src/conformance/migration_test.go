package conformance

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// Only deliberate language differences may override the unchecked contract.
// The two checked engines always use the same expectations and fresh sessions.
type checkedStep struct {
	Outcome
	Migrate string `json:"migrate,omitempty"`
}

func TestCheckedConformance(t *testing.T) {
	cases, err := Cases()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/checked.json")
	if err != nil {
		t.Fatal(err)
	}
	var changes map[string][]checkedStep
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&changes); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if steps, ok := changes[c.Name]; ok {
				checkMigration(t, &c, steps)
				delete(changes, c.Name)
			}
			runCheckedCase(t, c)
		})
	}
	for name := range changes {
		t.Errorf("no fixture for checked expectation %q", name)
	}
}

func checkMigration(t *testing.T, c *Case, steps []checkedStep) {
	t.Helper()
	if len(steps) != len(c.Steps) {
		t.Fatal("wrong number of checked steps")
	}
	for i, expected := range steps {
		original := c.Steps[i]
		if reflect.DeepEqual(original.Want, expected.Outcome) {
			t.Fatal("redundant checked expectation")
		}
		assertStaticDifference(t, expected.Outcome)
		if expected.Migrate != "" {
			original.Source = expected.Migrate
			runCheckedCase(t, Case{Name: c.Name + " migrated", Steps: []Step{original}})
		}
		c.Steps[i].Want = expected.Outcome
	}
}

func runCheckedCase(t *testing.T, c Case) {
	t.Helper()
	run := checkedPair(t, c)
	for i, step := range c.Steps {
		if got := run(step); !reflect.DeepEqual(got, step.Want) {
			t.Fatal(outcomeMismatch(c.Name, i, got, step.Want))
		}
	}
}

func TestModuleMigration(t *testing.T) {
	runCheckedCase(t, Case{Name: "module member access", Entry: "app/main.mk", Modules: map[string]string{
		"app/lib.mk": `import "../common.mk" as m;print("init");{"add":fn(x:i64){m.n+x}}`,
		"common.mk":  `{"n":40}`,
	}, Steps: []Step{
		{File: "app/main.mk", Source: `import lib as lib;lib.add(2)`, Want: Outcome{Value: &Value{"INTEGER", "42"}, Stdout: "init\n"}},
		{File: "next.mk", Source: `import "./lib.mk" as cached;cached==lib`, Want: Outcome{Value: &Value{"BOOLEAN", "true"}}},
		{File: "next.mk", Source: `lib.private`, Want: Outcome{Diagnostics: []Diagnostic{{Kind: "type", Message: "unknown field private on module app/lib.mk", Location: Location{"next.mk", 1, 5}}}}},
	}})
}

func TestModuleInitializationFailureAfterMigration(t *testing.T) {
	c := Case{Name: "module initialization failure", Modules: map[string]string{"lib.mk": `print("start");1 / 0; {}`}}
	run := checkedPair(t, c)
	got := run(Step{File: "entry.mk", Source: `import lib as lib;`})
	if got.Stdout != "start\n" || len(got.Diagnostics) != 1 {
		t.Fatal(got)
	}
	diag := got.Diagnostics[0]
	if diag.Kind != "runtime" || diag.Message != "division by zero" {
		t.Fatal(diag)
	}
	if len(diag.Stack) != 1 || diag.Stack[0].Name != "import" {
		t.Fatal(diag.Stack)
	}
}
func assertStaticDifference(t *testing.T, expected Outcome) {
	t.Helper()
	for _, diag := range expected.Diagnostics {
		if diag.Kind != "type" && diag.Kind != "semantic" {
			t.Fatal("engine-specific override", diag)
		}
	}
}
