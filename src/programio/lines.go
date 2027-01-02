// Package programio supplies engine-independent input stream handling.
package programio

import (
	"bufio"
	"context"
	"io"
	"sync"
)

// MaxLineBytes is the scanner buffer limit, including line delimiters.
const MaxLineBytes = 1024 * 1024

// Lines owns a single buffered scanner. REPL and program input may share it
// sequentially. NewLines borrows its reader, NewOwnedLines takes ownership.
type Lines struct {
	scanner *bufio.Scanner
	// Observe receives logical reads, including EOF, rather than scanner read-ahead.
	Observe func(string, bool, error)
	leased  bool
	ctx     context.Context
	close   func() error
	stop    func() bool
	closed  bool
}

func NewLines(in io.Reader) *Lines {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), MaxLineBytes)
	return &Lines{scanner: scanner}
}

// Next returns a line without its LF/CRLF delimiter, false at EOF, or a
// terminal reader/scanner error. An empty line is a present empty string.
// ScanLines also removes a trailing CR from the last unterminated line.
func (l *Lines) Next() (string, bool, error) {
	line, present, err := l.next()
	if l.Observe != nil {
		l.Observe(line, present, err)
	}
	return line, present, err
}

func (l *Lines) next() (string, bool, error) {
	if err := l.status(); err != nil {
		return "", false, err
	}
	present := l.scanner.Scan()
	if err := l.status(); err != nil {
		return "", false, err
	}
	if present {
		return l.scanner.Text(), true, nil
	}
	return "", false, l.scanner.Err()
}

// NewOwnedLines requires a Close that can interrupt a concurrent Read.
// Session operations are serialized. Only cancellation runs concurrently.
func NewOwnedLines(ctx context.Context, in io.ReadCloser) *Lines {
	l := NewLines(in)
	l.ctx = ctx
	l.close = sync.OnceValue(in.Close)
	l.stop = context.AfterFunc(ctx, func() { _ = l.close() })
	return l
}

func (l *Lines) status() error {
	if l.ctx != nil && l.ctx.Err() != nil {
		return l.ctx.Err()
	}
	if l.closed {
		return io.ErrClosedPipe
	}
	return nil
}

// Busy excludes competing program input. The REPL host still reads commands
// with Next between submissions using this same scanner.
func (l *Lines) Busy() bool { return l.leased }

func (l *Lines) Acquire() bool {
	if l.leased {
		return false
	}
	l.leased = true
	return true
}

// Release ends a program stream. Borrowed readers keep their buffered suffix.
func (l *Lines) Release() error {
	l.leased = false
	return l.Close()
}

// Close is also the host's final cleanup for an abandoned or unused source.
func (l *Lines) Close() error {
	if l.close == nil {
		return nil
	}
	l.closed = true
	l.stop()
	return l.close()
}
