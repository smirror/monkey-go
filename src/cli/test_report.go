package cli

import (
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/token"
	"strings"
)

func testFailure(span token.Span, message string) []diagnostic.Diagnostic {
	return []diagnostic.Diagnostic{{Kind: "test", Message: message, Span: span}}
}

func (s suite) report(name string, span token.Span, reports []diagnostic.Diagnostic) int {
	status := "ok"
	if len(reports) > 0 {
		status = "FAIL"
	}
	where := span.Start
	if where.Line == 0 {
		where = token.Position{Line: 1, Column: 1}
	}
	if _, err := fmt.Fprintf(s.streams.Out, "%s %q:%d:%d %s\n", status, s.path, where.Line, where.Column, name); err != nil {
		return ioFailure(s.streams.Err, err)
	}
	if len(reports) == 0 {
		return ExitOK
	}
	reportDiagnostics(s.streams.Err, reports)
	return ExitFailure
}

func (s suite) expectError(want string) int {
	const name = "expect-error"
	var span token.Span
	kind, message, _ := strings.Cut(want, " ")
	if message == "" {
		return s.report(name, span, testFailure(span, "expected // expect-error KIND MESSAGE"))
	}
	var got []diagnostic.Diagnostic
	switch kind {
	case "syntax", "macro", "semantic", "type":
		got = engine.NewTypeSessionWithModules(s.mode.modules).Analyze(s.path, s.source).Diagnostics
	case "runtime":
		got = s.invoke("").Diagnostics
	default:
		return s.report(name, span, testFailure(span, "unknown diagnostic kind: "+kind))
	}
	if len(got) == 1 {
		if string(got[0].Kind) == kind && got[0].Message == message {
			return s.report(name, got[0].Span, nil)
		}
	}
	failure := testFailure(span, fmt.Sprintf("expected exactly one %s error matching %q, got %d diagnostics", kind, message, len(got)))
	return s.report(name, span, append(failure, got...))
}
