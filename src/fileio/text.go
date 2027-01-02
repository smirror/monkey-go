package fileio

import (
	"bytes"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// ReadText reads UTF-8 text with exact newline bytes and a bounded size.
func (a Access) ReadText(name string) (string, Failure) {
	text, failure := a.readText(name)
	a.record("read", name, text, failure)
	return text, failure
}

func (a Access) readText(name string) (string, Failure) {
	data, failure := a.read(name, MaxTextBytes)
	if failure != "" {
		return "", failure
	}
	if !utf8.Valid(data) {
		return "", InvalidUTF8
	}
	return string(data), ""
}

// ReadBytes returns an independent snapshot without text decoding.
func (a Access) ReadBytes(name string) ([]byte, Failure) {
	data, failure := a.read(name, MaxBinaryBytes)
	if a.virtual != nil {
		a.record("readBytes", name, string(data), failure)
	}
	return data, failure
}

func (a Access) read(name string, limit int64) ([]byte, Failure) {
	path, failure := a.localPath(name, a.Read)
	if failure != "" {
		return nil, failure
	}
	if a.virtual != nil {
		return a.virtual.read(path, limit)
	}
	file, failure := a.openRegular(path, os.O_RDONLY)
	if failure != "" {
		return nil, failure
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	closeErr := file.Close()
	if err != nil {
		return nil, failureCode(err)
	}
	if int64(len(data)) > limit {
		return nil, TooLarge
	}
	if closeErr != nil {
		return nil, failureCode(closeErr)
	}
	return data, ""
}

// WriteText creates or replaces a regular UTF-8 file. Parent directories
// must exist. It returns bytes written on success, and is not atomic.
func (a Access) WriteText(name, text string) (int, Failure) {
	n, failure := a.writeText(name, text)
	a.record("write", name, text, failure)
	return n, failure
}

func (a Access) writeText(name, text string) (int, Failure) {
	path, failure := a.localPath(name, a.Write)
	if failure != "" {
		return 0, failure
	}
	if len(text) > MaxTextBytes {
		return 0, TooLarge
	}
	if !utf8.ValidString(text) {
		return 0, InvalidUTF8
	}
	if a.virtual != nil {
		return a.virtual.write(path, text)
	}
	return a.replace(path, strings.NewReader(text))
}

// WriteBytes uses the same grant and replacement semantics as WriteText.
func (a Access) WriteBytes(name string, data []byte) (int, Failure) {
	n, failure := a.writeBytes(name, data)
	if a.virtual != nil {
		a.record("writeBytes", name, string(data), failure)
	}
	return n, failure
}

func (a Access) writeBytes(name string, data []byte) (int, Failure) {
	path, failure := a.localPath(name, a.Write)
	if failure != "" {
		return 0, failure
	}
	if len(data) > MaxBinaryBytes {
		return 0, TooLarge
	}
	if a.virtual != nil {
		return a.virtual.write(path, string(data))
	}
	return a.replace(path, bytes.NewReader(data))
}

func (a Access) replace(path string, source io.WriterTo) (int, Failure) {
	file, failure := a.openRegular(path, os.O_WRONLY|os.O_CREATE)
	if failure != "" {
		return 0, failure
	}
	var n int64
	err := file.Truncate(0)
	if err == nil {
		n, err = source.WriteTo(file)
	}
	closeErr := file.Close()
	if err != nil {
		return 0, failureCode(err)
	}
	if closeErr != nil {
		return 0, failureCode(closeErr)
	}
	return int(n), ""
}
