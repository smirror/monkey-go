package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestStdio(t *testing.T) {
	var input strings.Builder
	for _, msg := range []string{
		`{"jsonrpc":"2.0","method":"initialize","params":{},"id":1}`,
		`{"jsonrpc":"2.0","method":"shutdown","id":2}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	} {
		fmt.Fprintf(&input, "Content-Length: %d\r\n\r\n%s", len(msg), msg)
	}
	for _, args := range [][]string{nil, {"--module-root", t.TempDir()}} {
		var out, d bytes.Buffer
		code := run(args, strings.NewReader(input.String()), &out, &d)
		if code != 0 || d.Len() != 0 {
			t.Fatal(code, d.String())
		}
		if !strings.Contains(out.String(), `"hoverProvider":true`) || strings.Count(out.String(), "Content-Length:") != 2 {
			t.Fatal(out.String())
		}
	}
}

func TestStartupErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"-h"}, 0}, {[]string{"extra.mk"}, 2}, {[]string{"--fs-root", "."}, 2},
		{[]string{"--module-root", t.TempDir() + "/missing"}, 1}, {nil, 1},
	} {
		var out, d bytes.Buffer
		got := run(tc.args, strings.NewReader(""), &out, &d)
		if got != tc.code || d.Len() == 0 {
			t.Fatal(tc, got, d.String())
		}
		if out.Len() != 0 {
			t.Fatal(out.String())
		}
	}
}
