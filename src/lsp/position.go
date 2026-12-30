// Package lsp serves checked Monkey documents over a local stdio connection.
package lsp

import (
	"monkey-go/src/fileio"
	"monkey-go/src/token"
	"strings"
	"unicode/utf16"
)

// Each edit resolves both ends against the same immutable buffer.
type buffer string

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type extent struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

// A missing coordinate must not default to the beginning of a document.
type inputPosition struct {
	Line      *int32 `json:"line"`
	Character *int32 `json:"character"`
}

func (p inputPosition) offset(text buffer) (int, bool) {
	if p.Line == nil || p.Character == nil {
		return 0, false
	}
	return text.offset(position{int(*p.Line), int(*p.Character)})
}

type editRange struct {
	Start inputPosition `json:"start"`
	End   inputPosition `json:"end"`
}

func (r editRange) offsets(text buffer) (int, int, bool) {
	start, left := r.Start.offset(text)
	end, right := r.End.offset(text)
	if !left || !right {
		return 0, 0, false
	}
	return start, end, start <= end
}

type change struct {
	Range *editRange `json:"range"`
	Text  *string    `json:"text"`
}

func coordinates(span token.Span) extent {
	text := buffer(span.Source.Text)
	return extent{text.at(span.Start), text.at(span.End)}
}

func (text buffer) at(p token.Position) position {
	line := string(text[:p.Offset])
	line = line[strings.LastIndexAny(line, "\r\n")+1:]
	column := 0
	for _, r := range line {
		column += utf16.RuneLen(r)
	}
	return position{p.Line - 1, column}
}

func (b buffer) lineStart(line int) (int, bool) {
	text := string(b)
	start := 0
	for range line {
		n := strings.IndexAny(text[start:], "\r\n")
		if n < 0 {
			return 0, false
		}
		start += n + 1
		if text[start-1] == '\r' && strings.HasPrefix(text[start:], "\n") {
			start++
		}
	}
	return start, line >= 0
}

// LSP clamps a column past the line end. Never split a surrogate pair.
func (text buffer) offset(p position) (int, bool) {
	start, ok := text.lineStart(p.Line)
	if !ok || p.Character < 0 {
		return 0, false
	}
	column := p.Character
	line := string(text[start:])
	if n := strings.IndexAny(line, "\r\n"); n >= 0 {
		line = line[:n]
	}
	for i, r := range line {
		if column == 0 {
			return start + i, true
		}
		column -= utf16.RuneLen(r)
		if column < 0 {
			return 0, false
		}
	}
	return start + len(line), true
}

func (text buffer) apply(edits []change) (string, bool) {
	for _, e := range edits {
		next, ok := text.edit(e)
		if !ok {
			return "", false
		}
		text = next
	}
	return string(text), true
}

func (text buffer) edit(e change) (buffer, bool) {
	if e.Text == nil || len(*e.Text) > fileio.MaxTextBytes {
		return "", false
	}
	if e.Range == nil {
		return buffer(*e.Text), true
	}
	a, b, ok := e.Range.offsets(text)
	if !ok || len(text)-(b-a)+len(*e.Text) > fileio.MaxTextBytes {
		return "", false
	}
	return text[:a] + buffer(*e.Text) + text[b:], true
}
