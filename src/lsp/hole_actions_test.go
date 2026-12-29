package lsp

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

func actionRequest(version, start, end int, only ...string) string {
	doc := fields{"uri": testURI, "version": version}
	params := fields{"textDocument": doc, "range": extent{position{0, start}, position{0, end}}}
	if len(only) > 0 {
		params["context"] = fields{"only": only}
	}
	msg, err := json.Marshal(fields{"jsonrpc": "2.0", "method": "textDocument/codeAction", "id": "a", "params": params})
	if err != nil {
		panic(err)
	}
	return string(msg)
}

func onlyItem(t *testing.T, value any) fields {
	t.Helper()
	list := value.([]any)
	if len(list) != 1 {
		t.Fatal(list)
	}
	return list[0].(fields)
}

func singleHoleEdit(t *testing.T, reply fields) change {
	t.Helper()
	action := onlyItem(t, reply["result"])
	if action["kind"] != "quickfix" {
		t.Fatal(action)
	}
	patch := onlyItem(t, action["edit"].(fields)["documentChanges"])
	target := patch["textDocument"].(fields)
	if target["version"] != float64(1) || target["uri"] != testURI {
		t.Fatal(target)
	}
	edit := onlyItem(t, patch["edits"])
	data, err := json.Marshal(edit["range"])
	if err != nil {
		t.Fatal(err)
	}
	var span editRange
	if err = json.Unmarshal(data, &span); err != nil {
		t.Fatal(err)
	}
	return change{Range: &span, Text: new(edit["newText"].(string))}
}

func TestVersionedHoleActions(t *testing.T) {
	const src = `fn id<T>(x:T)->T{?body};fn f(y:Bool)->Bool{?body}`
	n := strings.LastIndex(src, "?")
	reply := exchange(t, initialize, openText(src), actionRequest(1, n, n), shutdown, exit)
	if len(diagnostics(t, reply[1])) != 2 {
		t.Fatal(reply[1])
	}
	edit := singleHoleEdit(t, reply[2])
	if *edit.Text != "(y)" {
		t.Fatal(*edit.Text)
	}
	changeMsg := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{edit}})
	out := exchange(t, initialize, openText(src), changeMsg, actionRequest(1, n, n), actionRequest(2, n, n), shutdown, exit)
	left := diagnostics(t, out[2])
	if len(left) != 1 || !strings.Contains(left[0].(fields)["message"].(string), "expected T") {
		t.Fatal(left)
	}
	if out[3]["error"].(fields)["code"] != float64(-32801) || len(out[4]["result"].([]any)) != 0 {
		t.Fatal(out[3:5])
	}
}

func TestInvalidHoleActionRequests(t *testing.T) {
	const malformed = `{"jsonrpc":"2.0","method":"textDocument/codeAction","id":"a","params":[]}`
	out := exchange(t, initialize, malformed, actionRequest(1, 0, 0), openText(`let n:i64=?x`),
		actionRequest(1, 3, 1), actionRequest(1, -1, 0), shutdown, exit)
	for _, i := range []int{1, 2, 4, 5} {
		if out[i]["error"].(fields)["code"] != float64(-32602) {
			t.Error(out[i])
		}
	}
}

func TestHoleActionSelection(t *testing.T) {
	const src = `fn f(x:Bool)->Bool{?body}`
	start := strings.Index(src, "?")
	end := start + len("?body")
	out := exchange(t, initialize, openText(src),
		actionRequest(1, start, end, "refactor"), actionRequest(1, end, end), actionRequest(1, start, end+1),
		actionRequest(1, start, end, "refactor", "quickfix"), shutdown, exit)
	for _, reply := range out[2:5] {
		if len(reply["result"].([]any)) != 0 {
			t.Error(reply)
		}
	}
	if edit := singleHoleEdit(t, out[5]); *edit.Text != "(x)" {
		t.Fatal(*edit.Text)
	}
}

func TestHoleActionModuleOverlay(t *testing.T) {
	w := project(t)
	w.add("lib.mk", `{"flag":true}`)
	d := w.add("main.mk", `let lib=import("lib.mk");fn f(x:Bool)->Bool{?body};f(lib.flag)`)
	s := server{workspace: *w}
	n := strings.Index(d.text, "?")
	snapshot := d.result
	if len(s.actionsAt(d, n, n)) != 1 {
		t.Fatal(d.result.Diagnostics)
	}
	if s.open[d.name] != d || d.result != snapshot {
		t.Fatal("trial replaced the live document")
	}
	d.text += " "
	if got := s.actionsAt(d, n, n); len(got) != 0 {
		t.Fatal("stale hole produced actions", got)
	}
}
