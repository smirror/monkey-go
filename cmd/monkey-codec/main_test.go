package main

import (
	"io"
	"monkey-go/src/derive"
	"strings"
	"testing"
)

const schema = `export struct Packet { id:u8, active:Bool, code:u8 }`

func TestCommand(t *testing.T) {
	var out, stderr strings.Builder
	exit := run([]string{"Packet"}, strings.NewReader(schema), &out, &stderr)
	if exit != 0 || stderr.Len() != 0 {
		t.Fatal(exit, stderr.String())
	}
	if !strings.Contains(out.String(), "fn decode(") {
		t.Fatalf("missing decoder: %s", out.String())
	}
}

func TestCommandErrors(t *testing.T) {
	for _, tc := range []struct {
		args          []string
		input, reason string
		status        int
	}{
		{nil, schema, "usage:", 2},
		{[]string{"Packet"}, "export struct Packet { data: String }", "schema.mk:1:", 1},
		{[]string{"Packet"}, "\xff", "UTF-8", 1},
		{[]string{"Packet"}, `let x = import("file.mk"); ` + schema, "not_found", 1},
	} {
		var out, stderr strings.Builder
		exit := run(tc.args, strings.NewReader(tc.input), &out, &stderr)
		if exit != tc.status || out.Len() != 0 {
			t.Fatalf("%s: exit %d, output %q", tc.reason, exit, out.String())
		}
		if !strings.Contains(stderr.String(), tc.reason) {
			t.Fatalf("expected %q, got %q", tc.reason, stderr.String())
		}
	}
}

func BenchmarkCodecExternal(b *testing.B) {
	want, d := derive.Schema(schema).Codec("Packet")
	if len(d) != 0 {
		b.Fatal(d)
	}
	for b.Loop() {
		var out strings.Builder
		if run([]string{"Packet"}, strings.NewReader(schema), &out, io.Discard) != 0 || out.String() != want {
			b.Fatal(out.String())
		}
	}
}
