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

// Access borrows a host-owned Root. Its owner must close the Root after all
// sessions using it have finished. Read and Write are independent grants.
type Access struct {
	Root  *os.Root
	Read  bool
	Write bool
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

func localPath(name string) (string, Failure) {
	// Accept only slash-separated relative paths, not an OS-specific path.
	if !validRelativePath(name) {
		return "", InvalidPath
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
