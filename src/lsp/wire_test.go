package lsp

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func packet(s string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(s), s)
}

const initialize = `{"jsonrpc":"2.0","method":"initialize","params":{"capabilities":{}},"id":0}`
const shutdown = `{"jsonrpc":"2.0","method":"shutdown","params":null,"id":"end"}`
const exit = `{"jsonrpc":"2.0","method":"exit"}`

func exchange(t *testing.T, messages ...string) []fields {
	t.Helper()
	var input, output bytes.Buffer
	for _, message := range messages {
		input.WriteString(packet(message))
	}
	if err := Serve(&input, &output, nil); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(&output)
	var responses []fields
	for {
		body, err := readPacket(r)
		if err == io.EOF {
			return responses
		}
		if err != nil {
			t.Fatal(err)
		}
		var response fields
		if err = json.Unmarshal(body, &response); err != nil {
			t.Fatal(err)
		}
		if response["jsonrpc"] != "2.0" {
			t.Fatal(response)
		}
		responses = append(responses, response)
	}
}

func TestLSPFraming(t *testing.T) {
	const msg = "猫🐒"
	wire := "Content-Type: application/vscode-jsonrpc; charset=utf-8\r\ncontent-length: 7\r\n\r\n" + msg + packet("42")
	r := bufio.NewReader(strings.NewReader(wire))
	for _, want := range []string{msg, "42"} {
		got, err := readPacket(r)
		if err != nil || string(got) != want {
			t.Fatal(string(got), err)
		}
	}
}

func TestInvalidLSPFrame(t *testing.T) {
	for _, frame := range []string{
		"\r\n", "Content-Length: 4\n\nnull", "malformed\r\n\r\n",
		"Content-Length: -1\r\n\r\n", "Content-Length: 33554433\r\n\r\n",
		"Content-Length: 0\r\n" + packet("x"), "Content-Length: 4\r\n\r\nx",
		strings.Repeat("X: y\r\n", 1500) + packet("x"), strings.Repeat("x", 10000),
	} {
		if err := Serve(strings.NewReader(frame), io.Discard, nil); err == nil {
			t.Fatal("accepted invalid packet")
		}
	}
}

func TestRequestLifecycle(t *testing.T) {
	messages := []string{
		`{"jsonrpc":"2.0","method":"initialized"}`,
		`{"jsonrpc":"2.0","method":"unknown","id":7}`, initialize,
		`{"jsonrpc":"2.0","method":"initialized","params":{}}`,
		`{"jsonrpc":"2.0","method":"workspace/unknown","id":"🐒"}`,
		initialize, shutdown, `{"jsonrpc":"2.0","method":"shutdown","id":2}`,
		`{"jsonrpc":"2.0","method":"$/cancelRequest","params":{}}`, exit,
	}
	out := exchange(t, messages...)
	if len(out) != 6 {
		t.Fatal(out)
	}
	if out[1]["id"] != float64(0) || out[2]["id"] != "🐒" {
		t.Fatal(out)
	}
	if out[4]["id"] != "end" || out[4]["result"] != nil {
		t.Fatal(out)
	}
	for i, code := range map[int]int{0: -32002, 2: -32601, 3: -32600, 5: -32600} {
		if out[i]["error"].(fields)["code"] != float64(code) {
			t.Fatal(out[i])
		}
	}
}

func TestMalformedRequests(t *testing.T) {
	out := exchange(t, initialize, `{`, `[]`, `{}`, `{"jsonrpc":"2.0","id":true,"method":"shutdown"}`,
		`{"jsonrpc":"2.0","id":3,"method":"textDocument/hover","params":{}}`,
		`{"jsonrpc":"2.0","id":4,"method":"textDocument/definition","params":{"textDocument":{"uri":"missing"},"position":{"line":0,"character":0}}}`,
		shutdown, exit)
	for i, code := range []int{-32700, -32600, -32600, -32600, -32602, -32602} {
		if out[i+1]["error"].(fields)["code"] != float64(code) {
			t.Fatal(out)
		}
	}
}

type blockedWriter struct{ writes int }

func (w *blockedWriter) Write(p []byte) (int, error) {
	w.writes--
	if w.writes < 0 {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestTransportErrors(t *testing.T) {
	if err := Serve(strings.NewReader(packet(exit)), io.Discard, nil); err == nil {
		t.Fatal("premature exit")
	}
	for i := range 2 {
		if err := Serve(strings.NewReader(packet(initialize)), &blockedWriter{i}, nil); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	}
	if err := (&server{out: io.Discard}).send(fields{"bad": make(chan int)}); err == nil {
		t.Fatal("unsupported body")
	}
}
