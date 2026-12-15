package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"monkey-go/src/formatter"
	"os"
	"path/filepath"
	"strings"
)

type sourceFormat struct {
	path          string
	before, after string
	info          os.FileInfo
}

func formatArgs(args []string) (string, []string, error) {
	flags := flag.NewFlagSet("fmt", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Bool("check", false, "list files needing formatting")
	flags.Bool("diff", false, "print formatting changes")
	flags.Bool("write", false, "replace changed sources")
	if err := flags.Parse(args); err != nil {
		return "", nil, err
	}
	var mode string
	var count int
	flags.Visit(func(f *flag.Flag) {
		if f.Value.String() == "true" {
			mode = f.Name
			count++
		}
	})
	if flags.NArg() == 0 || count > 1 {
		return "", nil, fmt.Errorf("fmt needs source files and at most one mode")
	}
	if mode == "" && flags.NArg() != 1 {
		return "", nil, fmt.Errorf("fmt to stdout takes one source file")
	}
	return mode, flags.Args(), nil
}

func runFormat(args []string, streams Streams) int {
	mode, paths, err := formatArgs(args)
	if err != nil {
		return usageError(streams.Err, err.Error())
	}
	// Parse the whole batch before making any changes.
	var changes []sourceFormat
	for _, path := range paths {
		file, status := prepareFormat(path, mode == "write", streams)
		if status != ExitOK {
			return status
		}
		if file.before != file.after || mode == "" {
			changes = append(changes, file)
		}
	}
	return outputFormat(changes, mode, streams)
}

func outputFormat(changes []sourceFormat, mode string, streams Streams) int {
	for _, file := range changes {
		if err := file.output(streams.Out, mode); err != nil {
			return ioFailure(streams.Err, err)
		}
	}
	reportChanges := mode == "check" || mode == "diff"
	if reportChanges && len(changes) > 0 {
		return ExitFailure
	}
	return ExitOK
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

func (f sourceFormat) output(out io.Writer, mode string) error {
	switch mode {
	case "write":
		return f.replace()
	case "check":
		_, err := fmt.Fprintln(out, f.path)
		return err
	case "diff":
		_, err := io.WriteString(out, f.diff())
		return err
	default:
		_, err := io.WriteString(out, f.after)
		return err
	}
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

// Formatting preserves line breaks, so corresponding lines already match up.
func (f sourceFormat) diff() string {
	var out strings.Builder
	fmt.Fprintf(&out, "--- %s\n+++ %s\n", f.path, f.path)
	after := strings.Split(f.after, "\n")
	for i, line := range strings.Split(f.before, "\n") {
		if line == after[i] {
			continue
		}
		n := i + 1
		if n == len(after) && after[i] == "" {
			fmt.Fprintf(&out, "@@ -%d +%d,0 @@\n-%s\n\\ No newline at end of file\n", n, i, line)
			continue
		}
		marker := ""
		if n == len(after) {
			marker = "\n\\ No newline at end of file"
		}
		fmt.Fprintf(&out, "@@ -%d +%d @@\n-%s%s\n+%s%s\n", n, n, line, marker, after[i], marker)
	}
	return out.String()
}
