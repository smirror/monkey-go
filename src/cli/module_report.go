package cli

import (
	"crypto/sha256"
	"fmt"
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"path/filepath"
	"slices"
	"strings"
)

func (mode fileExecution) checkSource(path, source string, streams Streams) int {
	session := engine.NewTypeSessionWithModules(mode.modules)
	checked := session.Analyze(path, source)
	if !mode.inspect || len(checked.Diagnostics) > 0 {
		return reportDiagnostics(streams.Err, checked.Diagnostics)
	}
	name := mode.modules.Entry
	if name == "" {
		name = filepath.Base(path)
	}
	report := moduleReport(name, source, session, checked)
	if _, err := io.WriteString(streams.Out, report); err != nil {
		return ioFailure(streams.Err, err)
	}
	return ExitOK
}

// Hash the same source the checker saw, including comments and line endings.
// A path may contain control characters, so quote it on every line.
func moduleReport(name, source string, session *engine.TypeSession, entry *typecheck.Result) string {
	var out strings.Builder
	writeModuleHeader(&out, "entry", name, source, entry)
	for _, m := range session.CheckedModules() {
		src := m.Checked.Analysis.Program.Span().Source
		writeModuleHeader(&out, "module", m.Layout.ModulePath(), src.Text, m.Checked)
		for _, x := range session.ModuleExports(m.Layout) {
			fmt.Fprintf(&out, "  export %q\n", x.Signature)
		}
	}
	return out.String()
}

func writeModuleHeader(out *strings.Builder, kind, path, source string, checked *typecheck.Result) {
	fmt.Fprintf(out, "%s %q sha256=%x\n", kind, path, sha256.Sum256([]byte(source)))
	paths := make([]string, 0, len(checked.Imports))
	for _, layout := range checked.Imports {
		paths = append(paths, layout.ModulePath())
	}
	slices.Sort(paths)
	for _, name := range slices.Compact(paths) {
		fmt.Fprintf(out, "  import %q\n", name)
	}
}
