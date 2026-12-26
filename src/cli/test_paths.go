package cli

import (
	"fmt"
	"monkey-go/src/fileio"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func runTests(args []string, streams Streams, grants runFlags, files fileio.Access) int {
	paths, err := testFiles(args)
	if err != nil {
		return ioFailure(streams.Err, err)
	}
	status := ExitOK
	for _, path := range paths {
		if runWithModules([]string{path}, streams, grants, files) != ExitOK {
			status = ExitFailure
		}
	}
	return status
}

func testFiles(args []string) ([]string, error) {
	var paths []string
	for _, arg := range args {
		found, err := testPaths(arg)
		if err != nil {
			return nil, err
		}
		paths = append(paths, found...)
	}
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

func testPaths(arg string) ([]string, error) {
	info, err := os.Lstat(arg)
	if err != nil {
		return nil, err
	}
	if info.Mode().IsRegular() {
		return []string{arg}, nil
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("expected a regular file or directory: %s", arg)
	}
	entries, err := os.ReadDir(arg)
	if err != nil {
		return nil, err
	}
	return testDirectory(arg, entries)
}

func testDirectory(arg string, entries []os.DirEntry) ([]string, error) {
	var paths []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), "_test.mk") {
			paths = append(paths, filepath.Join(arg, entry.Name()))
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no *_test.mk files in %s", arg)
	}
	return paths, nil
}
