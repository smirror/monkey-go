package engine

import (
	"encoding/json"
	"fmt"
	"monkey-go/src/internal/editimpact"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

// TestEditCost emits one machine-readable row per state, not just an average
// over successful compilations. Rotate modes to avoid always running one last.
func TestEditCost(t *testing.T) {
	arg := os.Getenv("MONKEY_EDIT_SAMPLES")
	if arg == "" {
		t.Skip("set MONKEY_EDIT_SAMPLES to repeat fresh builds")
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 2 {
		t.Fatal("MONKEY_EDIT_SAMPLES must be >= 2")
	}
	modes := []string{"off", "module", "definition"}
	// Exclude one-time prelude initialization and first-use allocations.
	for _, mode := range modes {
		var warm editSample
		warm.Mode = mode
		warm.measure(t, editProject("none"), nil, editResults["none"])
	}
	for i := range n {
		for j, edit := range []string{"none", "comment", "leaf", "shared", "public"} {
			for k := range modes {
				measureSeries(t, i, edit, modes[(i+j+k)%len(modes)])
			}
		}
	}
}

type editSample struct {
	Iteration                 int
	Edit, State, Mode, Result string
	NS, Bytes                 map[string]int64
	ElapsedNS                 int64
	Targets                   map[string]int
	Impact                    *editCandidates `json:",omitempty"`
}

type editCandidates struct {
	Units                    int
	Status                   string
	Check, Run, MaySkipCheck []string
	Reasons                  map[string]string
}

func measureSeries(t *testing.T, i int, edit, mode string) {
	var previous editimpact.Snapshot
	for step, name := range []string{"none", edit, "none"} {
		files := editProject(name)
		state := []string{"before", "edited", "restored"}[step]
		sample := editSample{Iteration: i, Edit: edit, State: state, Mode: mode}
		previous = sample.measure(t, files, previous, editResults[name])
		data, err := json.Marshal(sample)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("EDIT %s\n", data)
	}
}

func (row *editSample) measure(t *testing.T, files map[string]string, previous editimpact.Snapshot, want string) editimpact.Snapshot {
	clock := newEditMeter(false)
	start := time.Now()
	built := rebuild(t, files, clock)
	next, diff := trackEdit(row.Mode, built, previous, clock)
	row.ElapsedNS = time.Since(start).Nanoseconds()
	alloc := newEditMeter(true)
	repeat := rebuild(t, files, alloc)
	_, again := trackEdit(row.Mode, repeat, previous, alloc)
	if built.result != want || repeat.result != want {
		t.Fatalf("results %q %q, want %q", built.result, repeat.result, want)
	}
	if !reflect.DeepEqual(again, diff) || !reflect.DeepEqual(clock.units, alloc.units) {
		t.Fatal("inconsistent impacts or phase targets")
	}
	checkEditCounts(t, clock, built.images)
	checkEditCounts(t, alloc, repeat.images)
	row.Result, row.NS, row.Bytes = built.result, clock.cost, alloc.cost
	row.Targets = clock.targets(built.images)
	if row.Mode != "off" {
		row.Impact = describeImpact(previous, next, diff)
	}
	return next
}

// A rejected edit has no snapshot. The restored state starts cold, not
// from the last successful graph. Never count rejection as a zero-cost hit.
func trackEdit(mode string, b editBuild, previous editimpact.Snapshot, m *editMeter) (editimpact.Snapshot, editimpact.Impact) {
	if mode == "off" || b.project.Root == nil {
		return nil, editimpact.Impact{}
	}
	m.start("track", mode)
	next := b.snapshot(mode)
	diff := editimpact.Compare(previous, next)
	m.stop()
	return next, diff
}

func describeImpact(before, after editimpact.Snapshot, diff editimpact.Impact) *editCandidates {
	if after == nil {
		return &editCandidates{Status: "rejected"}
	}
	r := &editCandidates{Units: len(after), Status: "compared", Reasons: map[string]string{}}
	if before == nil {
		r.Status = "cold"
	}
	r.MaySkipCheck = unaffectedChecks(after, diff.Check)
	for _, id := range diff.Check {
		r.Check = append(r.Check, editLabel(id))
	}
	for _, id := range diff.Run {
		r.Run = append(r.Run, editLabel(id))
	}
	for id, msg := range diff.Reasons {
		r.Reasons[editLabel(id)] = msg
	}
	return r
}

// Format the complement outside the measured tracking phase. All of these
// units were still checked in the current run.
func unaffectedChecks(after editimpact.Snapshot, check []editimpact.ID) []string {
	var labels []string
	for id := range after {
		if !slices.Contains(check, id) {
			labels = append(labels, editLabel(id))
		}
	}
	slices.Sort(labels)
	return labels
}

func editLabel(id editimpact.ID) string {
	if id.Name == "" {
		return id.Module
	}
	return id.Module + ":" + id.Name
}
