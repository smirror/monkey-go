package engine

import (
	"runtime"
	"time"
)

// Wall times and allocations come from separate rebuilds. Reading MemStats
// at each recursive import boundary would distort the time measurements.
type editMeter struct {
	bytes     bool
	phase     string
	started   time.Time
	allocated uint64
	cost      map[string]int64
	units     map[string]map[string]bool
}

func newEditMeter(bytes bool) *editMeter {
	return &editMeter{bytes: bytes, cost: map[string]int64{}, units: map[string]map[string]bool{}}
}

func (m *editMeter) start(phase, name string) {
	if m == nil {
		return
	}
	m.stop()
	if m.units[phase] == nil {
		m.units[phase] = map[string]bool{}
	}
	m.units[phase][name] = true
	m.phase = phase
	if m.bytes {
		m.allocated = editAllocated()
	} else {
		m.started = time.Now()
	}
}

func (m *editMeter) stop() {
	if m == nil || m.phase == "" {
		return
	}
	if m.bytes {
		m.cost[m.phase] += int64(editAllocated() - m.allocated)
	} else {
		m.cost[m.phase] += time.Since(m.started).Nanoseconds()
	}
	m.phase = ""
}

func (m *editMeter) targets(images int) map[string]int {
	counts := map[string]int{}
	for phase, units := range m.units {
		counts[phase] = len(units)
	}
	if images > 0 {
		counts["compile"] = images
	}
	return counts
}

func editAllocated() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.TotalAlloc
}
