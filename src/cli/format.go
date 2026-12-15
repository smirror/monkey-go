package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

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
