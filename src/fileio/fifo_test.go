//go:build linux || darwin

package fileio

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFIFODoesNotWaitForPeer(t *testing.T) {
	dir, root := testRoot(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0600); err != nil {
		t.Fatal(err)
	}
	grant := Access{Root: root, Read: true, Write: true}
	results := make(chan Failure, 4)
	go func() {
		_, r := grant.ReadText("pipe")
		results <- r
		_, w := grant.WriteText("pipe", "x")
		results <- w
		_, r = grant.ReadBytes("pipe")
		results <- r
		_, w = grant.WriteBytes("pipe", []byte{1})
		results <- w
	}()
	deadline := time.After(5 * time.Second)
	for range 4 {
		select {
		case got := <-results:
			if got != NotRegular {
				t.Fatal(got)
			}
		case <-deadline:
			t.Fatal("opening the FIFO blocked")
		}
	}
}
