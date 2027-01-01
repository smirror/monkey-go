package vmedit

import (
	"os"
	"runtime"
	"testing"
)

// Separate from latency and high-water RSS measurements. Amortize heap noise
// over independent sessions. Source maps and the prelude are already live at
// baseline; report source and instruction payloads separately in EDITPERF.
func TestEditStorage(t *testing.T) {
	mode := os.Getenv("MONKEY_REUSE_STORAGE")
	if mode == "" {
		t.Skip("set MONKEY_REUSE_STORAGE to full or incremental")
	}
	if mode != "full" && mode != "incremental" {
		t.Fatal(mode)
	}
	steps := editSequence()
	editRSS(t, steps, mode, 1)
	sessions := make([]EditSession, 32)
	baseline := liveBytes()
	for _, step := range steps {
		for i := range sessions {
			r := runPerfEdit(t, &sessions[i], mode, step)
			verifyPerfEdit(t, step.name, r, expectedEdit(step))
		}
		bytes := (liveBytes() - baseline) / int64(len(sessions))
		t.Logf("retained %s %s %d B/session", mode, step.name, bytes)
	}
	runtime.KeepAlive(steps)
	runtime.KeepAlive(sessions)
}

func liveBytes() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}
