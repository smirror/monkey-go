package fileio

import (
	"bytes"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

type readRequest struct {
	name  string
	limit int64
}

type writeRequest[T any] struct {
	name string
	data T
}

// ReadText reads UTF-8 text with exact newline bytes and a bounded size.
func (a Access) ReadText(name string) (string, Failure) {
	text, failure := decodeText(a.read(readRequest{name, MaxTextBytes}))
	a.record("read", name, text, failure)
	return text, failure
}

func decodeText(data []byte, failure Failure) (string, Failure) {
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
	data, failure := a.read(readRequest{name, MaxBinaryBytes})
	if a.virtual != nil {
		a.record("readBytes", name, string(data), failure)
	}
	return data, failure
}

func (a Access) read(req readRequest) ([]byte, Failure) {
	path, failure := a.localPath(req.name, a.Read)
	if failure != "" {
		return nil, failure
	}
	if a.virtual != nil {
		return a.virtual.read(path, req.limit)
	}
	file, failure := a.openRegular(path, os.O_RDONLY)
	if failure != "" {
		return nil, failure
	}
	return readAndClose(file, req.limit)
}

func readAndClose(file *os.File, limit int64) ([]byte, Failure) {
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
	n, failure := writeFile(a, writeRequest[string]{name, text}, textSource)
	a.record("write", name, text, failure)
	return n, failure
}

func textSource(req writeRequest[string]) (io.WriterTo, Failure) {
	text := req.data
	if len(text) > MaxTextBytes {
		return nil, TooLarge
	}
	if !utf8.ValidString(text) {
		return nil, InvalidUTF8
	}
	return strings.NewReader(text), ""
}

// WriteBytes uses the same grant and replacement semantics as WriteText.
func (a Access) WriteBytes(name string, data []byte) (int, Failure) {
	n, failure := writeFile(a, writeRequest[[]byte]{name, data}, binarySource)
	if a.virtual != nil {
		a.record("writeBytes", name, string(data), failure)
	}
	return n, failure
}

func binarySource(req writeRequest[[]byte]) (io.WriterTo, Failure) {
	data := req.data
	if len(data) > MaxBinaryBytes {
		return nil, TooLarge
	}
	return bytes.NewReader(data), ""
}

// Both backends must check the grant and path before inspecting the payload.
func writeFile[T string | []byte](a Access, req writeRequest[T], prepare func(writeRequest[T]) (io.WriterTo, Failure)) (int, Failure) {
	path, failure := a.localPath(req.name, a.Write)
	if failure != "" {
		return 0, failure
	}
	source, failure := prepare(req)
	if failure != "" {
		return 0, failure
	}
	if a.virtual != nil {
		return a.virtual.write(path, string(req.data))
	}
	return a.replace(writeRequest[io.WriterTo]{path, source})
}

func (a Access) replace(req writeRequest[io.WriterTo]) (int, Failure) {
	file, failure := a.openRegular(req.name, os.O_WRONLY|os.O_CREATE)
	if failure != "" {
		return 0, failure
	}
	return replaceAndClose(file, req.data)
}

func replaceAndClose(file *os.File, source io.WriterTo) (int, Failure) {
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
