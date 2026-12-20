package lsp

import (
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
)

type problem struct {
	Range    extent `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

type publication struct {
	URI         string    `json:"uri"`
	Version     int       `json:"version"`
	Diagnostics []problem `json:"diagnostics"`
}

func (d *document) diagnostics() publication {
	out := publication{URI: d.uri, Version: d.version}
	for _, report := range d.result.Diagnostics {
		where, message := diagnosticSite(d.name, report)
		out.Diagnostics = append(out.Diagnostics, problem{where, 1, "monkey", message})
	}
	for _, warning := range d.result.Warnings {
		if local(warning.Span, d.name) {
			out.Diagnostics = append(out.Diagnostics, problem{coordinates(warning.Span), 2, "monkey", warning.Message})
		}
	}
	return out
}

func local(span token.Span, name string) bool {
	return span.Source != nil && span.Source.Name == name
}

func diagnosticSite(name string, report diagnostic.Diagnostic) (extent, string) {
	site := report.Span
	message := string(report.Kind) + " error: " + report.Message
	if local(site, name) {
		return coordinates(site), message
	}
	if site.Source != nil {
		message = fmt.Sprintf("%s:%d:%d: %s", site.Source.Name, site.Start.Line, site.Start.Column, message)
	}
	for _, frame := range report.Stack {
		if local(frame.Span, name) {
			return coordinates(frame.Span), message
		}
	}
	return extent{}, message
}
