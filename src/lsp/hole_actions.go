package lsp

import (
	"encoding/json/v2"
	"maps"
	"slices"

	"monkey-go/src/synthesis"
	"monkey-go/src/typecheck"
)

func (s *server) holeActions(m message) error {
	var p params
	if json.Unmarshal(m.Params, &p) != nil {
		return s.reject(m.ID, -32602, "Invalid code action parameters")
	}
	d := s.document(p.Document.URI)
	if d == nil {
		return s.reject(m.ID, -32602, "Document is not open")
	}
	if v := p.Document.Version; v != nil && *v != d.version {
		return s.reject(m.ID, -32801, "Document changed")
	}
	start, a := p.Range.Start.offset(buffer(d.text))
	end, b := p.Range.End.offset(buffer(d.text))
	if !a || !b || end < start {
		return s.reject(m.ID, -32602, "Invalid code action range")
	}
	actions := []fields{}
	if len(p.Context.Only) == 0 || slices.Contains(p.Context.Only, "quickfix") {
		actions = s.actionsAt(d, start, end)
	}
	return s.send(fields{"id": m.ID, "result": actions})
}

func (s *server) actionsAt(d *document, start, end int) []fields {
	actions := []fields{}
	for _, h := range d.result.Holes {
		span := h.Span
		if span.Source.Text != d.text || start < span.Start.Offset || start >= span.End.Offset || end > span.End.Offset {
			continue
		}
		search := synthesis.Candidates(d.result, h, 16, func(text string) *typecheck.Result {
			// Overlay the tentative document, including for checked imports;
			// never publish its diagnostics or advance the live version.
			trial := *d
			trial.text = text
			w := s.workspace
			w.open = maps.Clone(w.open)
			w.open[trial.name] = &trial
			w.analyze(&trial, d.module)
			return trial.result
		})
		for _, term := range search.Expressions {
			edit := fields{"range": coordinates(span), "newText": "(" + term + ")"}
			change := fields{"textDocument": fields{"uri": d.uri, "version": d.version}, "edits": []fields{edit}}
			actions = append(actions, fields{"kind": "quickfix", "title": "Fill ?" + h.Name + " with " + term + " (type only)", "edit": fields{"documentChanges": []fields{change}}})
		}
		break
	}
	return actions
}
