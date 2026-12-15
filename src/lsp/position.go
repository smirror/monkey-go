// Package lsp serves checked Monkey documents over a local stdio connection.
package lsp

import (
	"monkey-go/src/fileio"
	"monkey-go/src/token"
	"strings"
	"unicode/utf16"
)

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

func (p inputPosition) offset(text string) (int, bool) {
	if p.Line == nil || p.Character == nil {
		return 0, false
	}
	return offset(text, position{int(*p.Line), int(*p.Character)})
}

type editRange struct {
	Start inputPosition `json:"start"`
	End   inputPosition `json:"end"`
}

type change struct {
	Range *editRange `json:"range"`
	Text  *string    `json:"text"`
}

func coordinates(span token.Span) extent {
	return extent{at(span.Source.Text, span.Start), at(span.Source.Text, span.End)}
}

func at(text string, p token.Position) position {
	line := text[:p.Offset]
	line = line[strings.LastIndexAny(line, "\r\n")+1:]
	column := 0
	for _, r := range line {
		column += utf16.RuneLen(r)
	}
	return position{p.Line - 1, column}
}

func lineStart(text string, line int) (int, bool) {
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
func offset(text string, p position) (int, bool) {
	start, ok := lineStart(text, p.Line)
	if !ok || p.Character < 0 {
		return 0, false
	}
	column := p.Character
	line := text[start:]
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

func applyChanges(text string, edits []change) (string, bool) {
	for _, e := range edits {
		if e.Text == nil || len(*e.Text) > fileio.MaxTextBytes {
			return "", false
		}
		if e.Range == nil {
			text = *e.Text
		} else {
			a, b, ok := bounds(text, *e.Range)
			if !ok || len(text)-(b-a)+len(*e.Text) > fileio.MaxTextBytes {
				return "", false
			}
			text = text[:a] + *e.Text + text[b:]
		}
	}
	return text, len(text) <= fileio.MaxTextBytes
}

func bounds(text string, r editRange) (int, int, bool) {
	a, left := r.Start.offset(text)
	b, right := r.End.offset(text)
	return a, b, left && right && a <= b
}
