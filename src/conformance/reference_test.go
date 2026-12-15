package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var monkeyBlock = regexp.MustCompile("(?ms)^```monkey\\r?\\n(.*?)^```\\r?$")
var sourceHeader = regexp.MustCompile(`^// ([a-zA-Z0-9_-]+\.mk)\b`)

func TestReferencePrograms(t *testing.T) {
	pages, err := filepath.Glob("../../docs/reference/*.md")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no reference pages: %v", err)
	}
	for _, page := range append(pages, "../../README.md") {
		t.Run(filepath.Base(page), func(t *testing.T) { testReferencePage(t, page) })
	}
}

// Each fenced program stands alone. Named module blocks are the dependencies
// of the following main.mk, with no host filesystem access.
func testReferencePage(t *testing.T, page string) {
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	modules := make(map[string]string)
	for i, block := range monkeyBlock.FindAllStringSubmatch(string(data), -1) {
		source := block[1]
		header := sourceHeader.FindStringSubmatch(source)
		if header != nil && header[1] != "main.mk" {
			modules[header[1]] = source
			continue
		}
		t.Run(fmt.Sprintf("block%d", i+1), func(t *testing.T) {
			runReferenceProgram(t, filepath.Base(page), source, modules)
		})
		modules = make(map[string]string)
	}
	if len(modules) > 0 {
		t.Fatal("module example without a main program")
	}
}

func runReferenceProgram(t *testing.T, page, source string, modules map[string]string) {
	in := "Monkey\n"
	c := Case{Name: t.Name(), Stdin: &in}
	step := Step{File: "main.mk", Source: source}
	if len(modules) > 0 {
		c.Entry = step.File
		c.Modules = modules
	}
	// The module example in the language specification demonstrates
	// unchecked HashMap indexing. Checked examples use namespace fields.
	if page == "language-spec.md" && len(modules) > 0 {
		step.Want = Outcome{Value: &Value{"UNIT", "()"}, Stdout: "42\n"}
		c.Steps = []Step{step}
		if err := c.Run(interpreter); err != nil {
			t.Fatal(err)
		}
		return
	}
	got := checkedPair(t, c)(step)
	if len(got.Diagnostics) > 0 {
		t.Fatalf("%s\n%+v", source, got.Diagnostics)
	}
}
