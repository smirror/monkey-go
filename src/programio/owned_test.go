package programio

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type blockedSource struct {
	*io.PipeReader
	started chan struct{}
}

func (src *blockedSource) Read(p []byte) (int, error) {
	close(src.started)
	return src.PipeReader.Read(p)
}

func TestOwnedLinesCancellationInterruptsRead(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	src := &blockedSource{reader, make(chan struct{})}
	lines := NewOwnedLines(ctx, src)
	done := make(chan error, 1)
	go func() { _, _, err := lines.Next(); done <- err }()
	<-src.started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel failed to interrupt read")
	}
	if err := lines.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseAndReuse(t *testing.T) {
	l := NewLines(strings.NewReader("a\nb\n"))
	if l.Busy() {
		t.Fatal("unexpected lease")
	}
	if !l.Acquire() || l.Acquire() {
		t.Fatal("lease exclusion")
	}
	assertLine(t, l, "a")
	if l.Release() != nil || l.Busy() {
		t.Fatal("borrowed reader not released")
	}
	assertLine(t, l, "b")
}

func TestCloseUnused(t *testing.T) {
	l := NewOwnedLines(t.Context(), io.NopCloser(strings.NewReader("hidden")))
	for range 2 {
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := l.Next(); err != io.ErrClosedPipe {
		t.Fatal(err)
	}
}
