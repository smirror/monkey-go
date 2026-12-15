package conformance

import (
	"fmt"
	"monkey-go/src/formatter"
	"os"
	"path/filepath"
	"reflect"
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
			name := filepath.Base(page)
			want := runReferenceProgram(t, name, source, modules)
			for path, module := range modules {
				modules[path] = formatted(t, path, module)
			}
			got := runReferenceProgram(t, name, formatted(t, name, source), modules)
			if !reflect.DeepEqual(got, want) {
				t.Fatal(outcomeMismatch(name, i, got, want))
			}
		})
		modules = make(map[string]string)
	}
	if len(modules) > 0 {
		t.Fatal("module example without a main program")
	}
}

func formatted(t *testing.T, name, source string) string {
	t.Helper()
	out, reports := formatter.Format(name, source)
	if len(reports) > 0 {
		t.Fatalf("%s: %v", source, reports)
	}
	if again, d := formatter.Format(name, out); again != out || len(d) != 0 {
		t.Fatalf("unstable formatting: %q -> %q: %v", out, again, d)
	}
	return out
}

func runReferenceProgram(t *testing.T, page, source string, modules map[string]string) Outcome {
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
		return step.Want
	}
	got := checkedPair(t, c)(step)
	if len(got.Diagnostics) > 0 {
		t.Fatalf("%s\n%+v", source, got.Diagnostics)
	}
	return got
}

func TestFormatExecution(t *testing.T) {
	for _, source := range []string{
		`let twice=macro(x){x+x};twice( 21 )`,
		`fn id[T](x:T)->T{x}; /*one*/ if let Some(v)=some(id(42)){v}else{0}`,
		"let mut n=0;while let Some(x)=[42].first(){\nn+=x;break\nn+=1\n};n",
	} {
		checkValue(t, source, "42")
		checkValue(t, formatted(t, "checked.mk", source), "42")
	}
}

func TestRemovedReferenceSurface(t *testing.T) {
	for _, source := range []string{
		"ref(1)", "let a:Ref[i64]=1", "read_ref(1)", "write_ref(1,2)",
		"(1).read()", "(1).write(2)", "let make=macro(){ref(1)}; make()",
	} {
		got := compareChecked(t, "print(0);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("unexpected execution of %s: %+v", source, got)
		}
	}
}

func TestUserReferenceNamesAcrossSubmissions(t *testing.T) {
	// Only the intrinsic names were removed. Exercise module exports,
	// ordinary methods and closure state in the same persistent session.
	run := checkedPair(t, Case{Name: t.Name(), Entry: "main.mk", Modules: map[string]string{
		"state.mk": `struct Ref{n:i64}
			method Ref.read(self){self.n}
			method Ref.write(mut self,x:i64)->Ref{self.n=x;self}
			fn ref(x:i64){Ref{n:x}}
			fn counter(){let mut n=0; fn(){n+=1;n}}
			{"Ref":Ref,"ref":ref,"counter":counter}`,
	}})
	for _, step := range []struct{ source, want string }{
		{`let lib=import("state.mk"); let a=lib.ref(1); let b=a.write(42); (a.read(),b.read())`, "(1, 42)"},
		{`let next=lib.counter();let shared=next;let other=lib.counter();(next(),shared(),other())`, "(1, 2, 1)"},
		{`(shared(),other(),a.read())`, "(3, 2, 1)"},
	} {
		got := run(Step{File: "main.mk", Source: step.source})
		if len(got.Diagnostics) != 0 {
			t.Fatalf("%s: %v", step.source, got.Diagnostics)
		}
		if got.Value == nil || got.Value.Inspect != step.want {
			t.Fatalf("%s: got %+v, want %s", step.source, got.Value, step.want)
		}
	}
}
