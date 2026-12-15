package lsp

import (
	"monkey-go/src/token"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestUTF16Positions(t *testing.T) {
	const text = "\t🐒e\u0301\r\n猫\rZ\n"
	for _, tc := range []struct {
		p      position
		offset int
	}{
		{position{0, 0}, 0}, {position{0, 1}, 1}, {position{0, 3}, 5},
		{position{0, 5}, 8}, {position{1, 0}, 10}, {position{1, 1}, 13},
		{position{2, 0}, 14}, {position{2, 1}, 15}, {position{3, 0}, 16},
	} {
		i, ok := buffer(text).offset(tc.p)
		if !ok || i != tc.offset {
			t.Fatal(tc, i, ok)
		}
		if got := buffer(text).at(token.Position{Line: tc.p.Line + 1, Offset: i}); got != tc.p {
			t.Fatal(tc, got)
		}
	}
	if got, ok := buffer(text).offset(position{1, 999}); !ok || got != 13 {
		t.Fatal(got, ok)
	}
}

func TestInvalidPositions(t *testing.T) {
	for _, p := range []position{{0, 1}, {-1, 1}, {0, -1}, {2, 0}} {
		if _, ok := buffer("🐒\n").offset(p); ok {
			t.Fatal(p)
		}
	}
}

func spanFrom(a, b position) *editRange {
	return &editRange{
		inputPosition{new(int32(a.Line)), new(int32(a.Character))},
		inputPosition{new(int32(b.Line)), new(int32(b.Character))},
	}
}

func TestPositionEdits(t *testing.T) {
	d := document{text: "🐒x\r\ny", version: 3}
	p := params{}
	v := 4
	p.Document.Version = &v
	p.Changes = []change{
		{Range: spanFrom(position{0, 2}, position{1, 0}), Text: new("Z")},
		{Range: spanFrom(position{0, 3}, position{0, 4}), Text: new("!")}}
	if !update(&d, p) || d.text != "🐒Z!" {
		t.Fatal(d)
	}
	if update(&d, p) {
		t.Fatal("reapplied stale edits")
	}
	v = 5
	p.Changes = []change{{Text: new("🐒")}, {Range: spanFrom(position{0, 1}, position{0, 2}), Text: new("bad")}}
	if update(&d, p) || d.version != 4 {
		t.Fatal("partial edit committed")
	}
	if d.text != "🐒Z!" {
		t.Fatal(d.text)
	}
}

func TestInvalidEdits(t *testing.T) {
	for _, edit := range []change{
		{}, {Text: new("bad"), Range: spanFrom(position{0, 2}, position{0, 1})},
		{Text: new("bad"), Range: spanFrom(position{0, 2}, position{1, 1})},
	} {
		if _, ok := buffer("ab").apply([]change{edit}); ok {
			t.Fatal(edit)
		}
	}
}

func FuzzPosition(f *testing.F) {
	f.Add("🐒日本\nα\r\n😀", uint16(8))
	f.Add("", uint16(0))
	f.Fuzz(func(t *testing.T, text string, index uint16) {
		if !utf8.ValidString(text) {
			return
		}
		n := int(index) % (len(text) + 1)
		if n < len(text) && !utf8.RuneStart(text[n]) {
			return
		}
		if n > 0 && strings.HasPrefix(text[n-1:], "\r\n") {
			return
		}
		before := strings.ReplaceAll(text[:n], "\r\n", "\n")
		line := 1 + strings.Count(before, "\n") + strings.Count(before, "\r")
		p := buffer(text).at(token.Position{Line: line, Offset: n})
		if got, ok := buffer(text).offset(p); !ok || got != n {
			t.Fatal(n, got, p)
		}
	})
}
