package lsp

import (
	"maps"
	"slices"

	"monkey-go/src/synthesis"
	"monkey-go/src/typecheck"
)

func (s *server) holeActions(m message, p params, d *document) error {
	if v := p.Document.Version; v != nil && *v != d.version {
		return s.reject(m.ID, -32801, "Document changed")
	}
	start, end, ok := p.Range.offsets(buffer(d.text))
	if !ok {
		return s.reject(m.ID, -32602, "Invalid code action range")
	}
	actions := []fields{}
	if len(p.Context.Only) == 0 || slices.Contains(p.Context.Only, "quickfix") {
		actions = s.actionsAt(d, start, end)
	}
	return s.send(fields{"id": m.ID, "result": actions})
}

func (s *server) actionsAt(d *document, start, end int) []fields {
	for _, h := range d.result.Holes {
		span := h.Span
		if span.Source == nil || span.Source.Text != d.text {
			continue
		}
		if !contains(span, start) || end > span.End.Offset {
			continue
		}
		return s.fixesForHole(d, h)
	}
	return []fields{}
}

func (s *server) fixesForHole(d *document, h typecheck.TypedHole) []fields {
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
	actions := make([]fields, 0, len(search.Expressions))
	for _, term := range search.Expressions {
		edit := fields{"range": coordinates(h.Span), "newText": "(" + term + ")"}
		change := fields{"textDocument": fields{"uri": d.uri, "version": d.version}, "edits": []fields{edit}}
		actions = append(actions, fields{"kind": "quickfix", "title": "Fill ?" + h.Name + " with " + term + " (type only)", "edit": fields{"documentChanges": []fields{change}}})
	}
	return actions
}
