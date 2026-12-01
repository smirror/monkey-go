package fileio

import (
	"io"
	"os"
	"unicode/utf8"
)

// ReadText reads UTF-8 text with exact newline bytes and a bounded size.
func (a Access) ReadText(name string) (string, Failure) {
	if a.Root == nil || !a.Read {
		return "", Denied
	}
	path, failure := localPath(name)
	if failure != "" {
		return "", failure
	}
	file, err := a.Root.Open(path)
	if err != nil {
		return "", failureCode(err)
	}
	defer func() { _ = file.Close() }()
	return readText(file)
}

func readText(file *os.File) (string, Failure) {
	if failure := regularFile(file); failure != "" {
		return "", failure
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxTextBytes+1))
	if err != nil {
		return "", failureCode(err)
	}
	if failure := validateText(data); failure != "" {
		return "", failure
	}
	return string(data), ""
}

func validateText(data []byte) Failure {
	if len(data) > MaxTextBytes {
		return TooLarge
	}
	if !utf8.Valid(data) {
		return InvalidUTF8
	}
	return ""
}

// WriteText creates or replaces a regular UTF-8 file. Parent directories
// must exist. It returns bytes written on success, and is not atomic.
func (a Access) WriteText(name, text string) (int, Failure) {
	if a.Root == nil || !a.Write {
		return 0, Denied
	}
	path, failure := localPath(name)
	if failure != "" {
		return 0, failure
	}
	if failure := validateText([]byte(text)); failure != "" {
		return 0, failure
	}
	file, err := a.Root.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return 0, failureCode(err)
	}
	return writeAndClose(file, text)
}

func writeAndClose(file *os.File, text string) (int, Failure) {
	n, failure := writeText(file, text)
	closeFailure := failureCode(file.Close())
	if failure != "" {
		return 0, failure
	}
	if closeFailure != "" {
		return 0, closeFailure
	}
	return n, ""
}

func writeText(file *os.File, text string) (int, Failure) {
	if failure := regularFile(file); failure != "" {
		return 0, failure
	}
	if err := file.Truncate(0); err != nil {
		return 0, failureCode(err)
	}
	n, err := file.WriteString(text)
	if err != nil {
		return 0, failureCode(err)
	}
	return n, ""
}
