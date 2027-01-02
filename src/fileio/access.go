// Package fileio defines explicit, host-owned rooted filesystem capabilities.
// A zero Access denies all file operations.
package fileio

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Access borrows a host-owned Root or a Virtual filesystem. Read and Write
// are independent grants. The owner closes the Root after all sessions finish.
type Access struct {
	Root    *os.Root
	virtual *Virtual
	Read    bool
	Write   bool
}

// Failure is a stable, non-sensitive failure code. Empty means success.
// Host paths, raw operating-system errors and file contents are not disclosed.
type Failure string

const (
	Denied      Failure = "permission_denied"
	InvalidPath Failure = "invalid_path"
	NotFound    Failure = "not_found"
	InvalidUTF8 Failure = "invalid_utf8"
	TooLarge    Failure = "too_large"
	NotRegular  Failure = "not_regular_file"
	IOFailure   Failure = "io_error"
)

const MaxTextBytes = 16 * 1024 * 1024
const MaxBinaryBytes = 1 << 20

func (a Access) granted(enabled bool) bool {
	return enabled && (a.Root != nil || a.virtual != nil)
}

func (a Access) localPath(name string, enabled bool) (string, Failure) {
	if !a.granted(enabled) {
		return "", Denied
	}
	// Accept only slash-separated relative paths, not an OS-specific path.
	if !validRelativePath(name) {
		return "", InvalidPath
	}
	if a.virtual != nil {
		return name, ""
	}
	path, err := filepath.Localize(name)
	if err != nil {
		return "", InvalidPath
	}
	return path, ""
}

func validRelativePath(name string) bool {
	if name == "." {
		return false
	}
	return fs.ValidPath(name) && !strings.ContainsAny(name, "\\\x00")
}

func failureCode(err error) Failure {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, fs.ErrNotExist):
		return NotFound
	case errors.Is(err, fs.ErrPermission):
		return Denied
	case errors.Is(err, fs.ErrInvalid):
		return InvalidPath
	default:
		return IOFailure
	}
}

// Reject special files before opening them, then check the actual handle
// before reading or truncating it. A FIFO must not wait for another endpoint.
func (a Access) openRegular(path string, flags int) (*os.File, Failure) {
	if info, err := a.Root.Stat(path); err == nil && !info.Mode().IsRegular() {
		return nil, NotRegular
	}
	file, err := a.Root.OpenFile(path, flags|nonblock, 0600)
	if err != nil {
		return nil, failureCode(err)
	}
	if problem := regularFile(file); problem != "" {
		_ = file.Close()
		return nil, problem
	}
	return file, ""
}

func regularFile(file *os.File) Failure {
	info, err := file.Stat()
	if err != nil {
		return failureCode(err)
	}
	if !info.Mode().IsRegular() {
		return NotRegular
	}
	return ""
}
