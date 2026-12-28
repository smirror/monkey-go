package lsp

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

func actionRequest(version int, at int) string {
	doc := fields{"uri": testURI, "version": version}
	p := position{0, at}
	msg, err := json.Marshal(fields{"jsonrpc": "2.0", "method": "textDocument/codeAction", "id": "a", "params": fields{"textDocument": doc, "range": extent{p, p}}})
	if err != nil {
		panic(err)
	}
	return string(msg)
}

func TestVersionedHoleActions(t *testing.T) {
	const src = `fn id<T>(x:T)->T{?body};fn f(y:Bool)->Bool{?body}`
	n := strings.LastIndex(src, "?")
	reply := exchange(t, initialize, openText(src), actionRequest(1, n), shutdown, exit)
	if len(diagnostics(t, reply[1])) != 2 {
		t.Fatal(reply[1])
	}
	list := reply[2]["result"].([]any)
	if len(list) != 1 {
		t.Fatal(list)
	}
	action := list[0].(fields)
	patch := action["edit"].(fields)["documentChanges"].([]any)[0].(fields)
	target := patch["textDocument"].(fields)
	edit := patch["edits"].([]any)[0].(fields)
	if target["version"] != float64(1) || target["uri"] != testURI || edit["newText"] != "(y)" {
		t.Fatal(action)
	}
	data, err := json.Marshal(edit["range"])
	if err != nil {
		t.Fatal(err)
	}
	var span editRange
	if err = json.Unmarshal(data, &span); err != nil {
		t.Fatal(err)
	}
	text := edit["newText"].(string)
	changeMsg := documentMessage("didChange", fields{"version": 2}, fields{"contentChanges": []change{{Range: &span, Text: &text}}})
	out := exchange(t, initialize, openText(src), changeMsg, actionRequest(1, n), actionRequest(2, n), shutdown, exit)
	left := diagnostics(t, out[2])
	if len(left) != 1 || !strings.Contains(left[0].(fields)["message"].(string), "expected T") {
		t.Fatal(left)
	}
	if out[3]["error"].(fields)["code"] != float64(-32801) || len(out[4]["result"].([]any)) != 0 {
		t.Fatal(out[3:5])
	}
}
