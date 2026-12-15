package cli

import (
	"errors"
	"fmt"
	"monkey-go/src/formatter"
	"os"
	"path/filepath"
)

type sourceFormat struct {
	path          string
	before, after string
	info          os.FileInfo
}

func prepareFormat(path string, write bool, streams Streams) (sourceFormat, int) {
	file := sourceFormat{path: path}
	if write {
		info, err := os.Lstat(path)
		if err != nil {
			return file, ioFailure(streams.Err, err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
			return file, ioFailure(streams.Err, fmt.Errorf("fmt --write requires a writable regular file: %s", path))
		}
		file.info = info
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return file, ioFailure(streams.Err, err)
	}
	file.before = string(src)
	out, reports := formatter.Format(path, file.before)
	file.after = out
	return file, reportDiagnostics(streams.Err, reports)
}

func (f sourceFormat) replace() (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".monkey-fmt-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmp.Name()))
		}
	}()
	if _, err = tmp.WriteString(f.after); err == nil {
		err = tmp.Chmod(f.info.Mode().Perm())
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := f.checkUnchanged(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.path)
}

func (f sourceFormat) checkUnchanged() error {
	current, err := os.Lstat(f.path)
	if err != nil {
		return err
	}
	if !os.SameFile(current, f.info) || current.Mode() != f.info.Mode() {
		return fmt.Errorf("file changed while formatting: %s", f.path)
	}
	data, err := os.ReadFile(f.path)
	if err != nil {
		return err
	}
	if string(data) != f.before {
		return fmt.Errorf("file changed while formatting: %s", f.path)
	}
	return nil
}
