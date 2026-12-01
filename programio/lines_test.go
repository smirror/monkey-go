package programio

import (
	"errors"
	"strings"
	"testing"
)

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestLines(t *testing.T) {
	lines := NewLines(strings.NewReader("日本\r\n\nlast\r"))
	for _, want := range []string{"日本", "", "last"} {
		assertLine(t, lines, want)
	}
}

func assertLine(t *testing.T, lines *Lines, want string) {
	t.Helper()
	got, present, err := lines.Next()
	if err != nil || !present {
		t.Fatalf("unexpected end: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRepeatedEOF(t *testing.T) {
	lines := NewLines(strings.NewReader("last"))
	assertLine(t, lines, "last")
	for range 2 {
		got, present, err := lines.Next()
		if err != nil || present {
			t.Fatalf("EOF = %v, %v", present, err)
		}
		if got != "" {
			t.Fatalf("EOF has unexpected data: %q", got)
		}
	}
}

func TestLineReadFailures(t *testing.T) {
	lines := NewLines(brokenReader{})
	if _, present, err := lines.Next(); present || err == nil {
		t.Fatal("read failure was not returned")
	}
	lines = NewLines(strings.NewReader(strings.Repeat("a", MaxLineBytes+1)))
	if _, present, err := lines.Next(); present || err == nil {
		t.Fatal("oversized line accepted")
	}
}
