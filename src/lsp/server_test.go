package lsp

import (
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
)

const testURI = "untitled:editor.mk"

func documentMessage(method string, doc fields, extra fields) string {
	doc["uri"] = testURI
	p := fields{"textDocument": doc}
	for k, v := range extra {
		p[k] = v
	}
	raw, err := json.Marshal(fields{"jsonrpc": "2.0", "method": "textDocument/" + method, "params": p})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func ask(method string, at position) string {
	p := fields{"textDocument": fields{"uri": testURI}, "position": at}
	raw, err := json.Marshal(fields{"jsonrpc": "2.0", "id": method, "method": "textDocument/" + method, "params": p})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func openText(text string) string {
	return documentMessage("didOpen", fields{"version": 1, "text": text}, nil)
}

func diagnostics(t *testing.T, notification fields) []any {
	t.Helper()
	if notification["method"] != "textDocument/publishDiagnostics" {
		t.Fatal(notification)
	}
	p := notification["params"].(fields)
	if p["uri"] != testURI {
		t.Fatal(notification)
	}
	return p["diagnostics"].([]any)
}

func TestSessionUTF16(t *testing.T) {
	out := exchange(t, initialize, openText("let a=\"🐒\";let x=42;\r\nx"), ask("hover", position{1, 0}),
		ask("definition", position{1, 0}), ask("hover", position{0, 8}), ask("hover", position{0, 0}), shutdown, exit)
	if len(diagnostics(t, out[1])) != 0 {
		t.Fatal(out)
	}
	hover := out[2]["result"].(fields)
	if hover["contents"].(fields)["value"] != "x: i64" {
		t.Fatal(hover)
	}
	loc := out[3]["result"].(fields)
	start := loc["range"].(fields)["start"].(fields)
	if start["character"] != float64(15) || loc["uri"] != testURI {
		t.Fatal(loc)
	}
	if out[4]["error"].(fields)["code"] != float64(-32602) || out[5]["result"] != nil {
		t.Fatal(out)
	}
}

func TestIncrementalEditing(t *testing.T) {
	open := openText("let x:i64=\"🐒\"")
	r := spanFrom(position{0, 10}, position{0, 14})
	edit := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{{Range: r, Text: new("42")}}})
	save := documentMessage("didSave", fields{}, nil)
	closeDoc := documentMessage("didClose", fields{}, nil)
	out := exchange(t, initialize, open, open, edit, edit, save, closeDoc, closeDoc, shutdown, exit)
	if len(out) != 6 {
		t.Fatal(out)
	}
	problems := diagnostics(t, out[1])
	site := problems[0].(fields)["range"].(fields)
	if site["end"].(fields)["character"] != float64(14) {
		t.Fatal(site)
	}
	for _, n := range out[2:5] {
		if n["params"].(fields)["version"] != float64(2) || len(diagnostics(t, n)) != 0 {
			t.Fatal(n)
		}
	}
}

func TestCompletionAfterFullReplacement(t *testing.T) {
	open := openText("42")
	edit := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{{Text: new(`let s=import("std:test");s.`)}}})
	out := exchange(t, initialize, open, edit, ask("completion", position{0, 200}), shutdown, exit)
	if len(diagnostics(t, out[2])) == 0 {
		t.Fatal(out)
	}
	items := out[3]["result"].([]any)
	if len(items) != 2 {
		t.Fatal(items)
	}
	if items[0].(fields)["label"] != "assert" || items[1].(fields)["label"] != "equal" {
		t.Fatal(items)
	}
}

func TestNoImplicitWorkspace(t *testing.T) {
	out := exchange(t, `{"jsonrpc":"2.0","method":"initialize","params":{"rootUri":"file:///"},"id":1}`,
		openText(`print("no execution");import("file.mk")`), shutdown, exit)
	p := diagnostics(t, out[1])
	if !strings.Contains(p[0].(fields)["message"].(string), "module loading is disabled") {
		t.Fatal(out)
	}
}

func TestInvalidNotifications(t *testing.T) {
	empty := documentMessage("didOpen", fields{}, nil)
	out := exchange(t, initialize, empty, `{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"","version":1,"text":""}}}`,
		openText("42"), documentMessage("didChange", fields{}, nil), documentMessage("unknown", fields{}, nil), shutdown, exit)
	if len(out) != 3 {
		t.Fatal(out)
	}
}

func TestPublishErrors(t *testing.T) {
	messages := packet(initialize) + packet(openText("42")) + packet(documentMessage("didClose", fields{}, nil))
	for _, n := range []int{2, 4} {
		if err := Serve(strings.NewReader(messages), &blockedWriter{n}, nil); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	}
}

func TestMissingCoordinates(t *testing.T) {
	doc := fields{"version": 2}
	change := func(r fields) string {
		return documentMessage("didChange", doc, fields{"contentChanges": []fields{{"text": "bad", "range": r}}})
	}
	point := fields{"line": 0, "character": 0}
	missing := fields{"line": 0}
	hover := `{"jsonrpc":"2.0","id":1,"method":"textDocument/hover","params":{"textDocument":{"uri":"untitled:editor.mk"},"position":{"character":4}}}`
	out := exchange(t, initialize, openText("let x=42"), change(fields{}), change(fields{"start": point}), change(fields{"start": missing, "end": point}), hover, ask("hover", position{0, 4}), shutdown, exit)
	if len(out) != 5 || out[2]["error"].(fields)["code"] != float64(-32602) {
		t.Fatal(out)
	}
	if got := out[3]["result"].(fields)["contents"].(fields)["value"]; got != "x: i64" {
		t.Fatal(got)
	}
}
