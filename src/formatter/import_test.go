package formatter

import "testing"

func TestFormatImportStatements(t *testing.T) {
	const input = "import  std . math  as m\nfrom  app . utils import  run as  execute; execute()"
	const want = "import std.math as m\nfrom app.utils import run as execute; execute()"
	for _, source := range []string{input, want} {
		got, reports := Format("test.mk", source)
		if len(reports) != 0 || got != want {
			t.Fatalf("format: %v\n%s", reports, got)
		}
	}
}
