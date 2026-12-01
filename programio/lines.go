// Package programio supplies engine-independent input stream handling.
package programio

import (
	"bufio"
	"io"
)

// MaxLineBytes is the scanner buffer limit, including line delimiters.
const MaxLineBytes = 1024 * 1024

// Lines owns a single buffered scanner. REPL and program input may share it
// sequentially; the host retains ownership of the underlying reader.
type Lines struct {
	scanner *bufio.Scanner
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
	if l.scanner.Scan() {
		return l.scanner.Text(), true, nil
	}
	return "", false, l.scanner.Err()
}
