package cli

import (
	"crypto/rand"
	"io"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/semantic"
	"strings"
)

// The suite is copied so a writable test never replaces the caller's grant.
func (s suite) invoke(name string) (result engine.Result) {
	if s.mode.files.Write {
		parent := s.mode.files.Root
		dir := ".monkey-test-" + rand.Text()
		if err := parent.Mkdir(dir, 0700); err != nil {
			addTestIO(&result, err)
			return
		}
		defer func() { addTestIO(&result, parent.RemoveAll(dir)) }()
		child, err := parent.OpenRoot(dir)
		if err != nil {
			addTestIO(&result, err)
			return
		}
		defer func() { addTestIO(&result, child.Close()) }()
		s.mode.files.Root = child
	}
	execute := s.mode.executor(nil, Streams{In: strings.NewReader(""), Out: io.Discard})
	// A top-level return must never supply the test's result.
	setup := execute(s.path, s.source)
	if name == "" || len(setup.Diagnostics) > 0 {
		return setup
	}
	// Take the value before calling so a same-named macro can't intercept the call.
	return execute("<test>", "("+name+", ())[0]()")
}

func addTestIO(result *engine.Result, err error) {
	if err != nil {
		result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{Kind: diagnostic.IO, Message: err.Error()})
	}
}

func (s suite) execute(b semantic.Binding) []diagnostic.Diagnostic {
	result := s.invoke(b.Symbol.Name)
	if len(result.Diagnostics) > 0 {
		return result.Diagnostics
	}
	switch v := result.Value.(type) {
	case *object.Boolean:
		if !v.Value {
			return testFailure(b.Span, "returned false")
		}
	case *object.Result:
		payload, ok := v.Get()
		if !ok {
			return testFailure(b.Span, payload.Inspect())
		}
	default:
		return testFailure(b.Span, "invalid test result")
	}
	return nil
}
