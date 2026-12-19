package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Isolate a declaration with its original body. It must type-check using
// only predeclared names, without any package state.
func flightSource(t *testing.T, path, name string) string {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != name {
			continue
		}
		hasMath := importsMath(f)
		f.Decls = []ast.Decl{fn}
		f.Imports = nil
		f.Name.Name = "main"
		var b bytes.Buffer
		if err := format.Node(&b, fs, f); err != nil {
			t.Fatal(err)
		}
		if hasMath {
			return strings.NewReplacer("math.MinInt64", strconv.FormatInt(math.MinInt64, 10),
				"math.MaxInt64", strconv.FormatInt(math.MaxInt64, 10)).Replace(b.String())
		}
		return b.String()
	}
	t.Fatalf("missing %s in %s", name, path)
	return ""
}

// The isolated program has no imports. Inline only these two constants
// when the original file imports the standard math package by that name.
func importsMath(f *ast.File) bool {
	for _, imp := range f.Imports {
		if imp.Name == nil && imp.Path.Value == `"math"` {
			return true
		}
	}
	return false
}

// Flight supports int only. On a 64-bit target, conversions between
// int and int64 preserve every value. Reject all other calls and casts.
func flightIntSource(src string) (string, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "input.go", src, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	info := &types.Info{Types: make(map[ast.Expr]types.TypeAndValue), Uses: make(map[*ast.Ident]types.Object)}
	cfg := &types.Config{Sizes: types.SizesFor("gc", "amd64")}
	if _, err := cfg.Check("main", fs, []*ast.File{f}, info); err != nil {
		return "", err
	}
	translated := []byte(src)
	for id, obj := range info.Uses {
		if obj == types.Universe.Lookup("int64") {
			copy(translated[fs.Position(id.Pos()).Offset:], "int  ")
		}
	}
	if err := eraseFlightCasts(translated, fs, info); err != nil {
		return "", err
	}
	formatted, err := format.Source(translated)
	return string(formatted), err
}

func eraseFlightCasts(src []byte, fs *token.FileSet, info *types.Info) error {
	for expr, tv := range info.Types {
		call, ok := expr.(*ast.CallExpr)
		if !ok {
			continue
		}
		if !info.Types[call.Fun].IsType() || len(call.Args) != 1 {
			return fmt.Errorf("unsupported call at %v", fs.Position(call.Pos()))
		}
		if !flightInt(tv.Type) || !flightInt(info.TypeOf(call.Args[0])) {
			return fmt.Errorf("cast changes the input domain at %v", fs.Position(call.Pos()))
		}
		// Keep the parentheses and the original offsets of nested casts.
		start, end := fs.Position(call.Fun.Pos()).Offset, fs.Position(call.Fun.End()).Offset
		copy(src[start:end], strings.Repeat(" ", end-start))
	}
	return nil
}

func flightInt(typ types.Type) bool {
	return typ == types.Typ[types.Int] || typ == types.Typ[types.Int64]
}

func flightFunction(t *testing.T, tool, name, source string) string {
	t.Helper()
	normalized, err := flightIntSource(source)
	if err != nil {
		t.Fatal(err)
	}
	path := artifact(t, name+".go", normalized)
	out := testCommand(t, exec.CommandContext(t.Context(), tool, path))
	var definitions []string
	if err := json.Unmarshal([]byte(out), &definitions); err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 1 {
		t.Fatalf("expected one translated definition in %s", path)
	}
	return fmt.Sprintf("def %s : Go.Program := ⟨[\n%s]⟩\n", name, definitions[0])
}

func TestFlightGo(t *testing.T) {
	tool := os.Getenv("MONKEY_TEST_GOTOLHL")
	if tool == "" {
		t.Skip("requires pinned gotolhl and Go.Semantics.Interp")
	}
	if strconv.IntSize != 64 {
		t.Fatal("the Flight Go model requires 64-bit int")
	}
	source, err := os.ReadFile("testdata/flight/Properties.lean")
	if err != nil {
		t.Fatal(err)
	}
	arity := flightFunction(t, tool, "arity", flightSource(t, "../typecheck/calls.go", "validArity"))
	position := flightFunction(t, tool, "position", flightSource(t, "../sequence/index.go", "Position"))
	addition := flightFunction(t, tool, "addition", flightSource(t, "../evaluator/checked_i64.go", "checkedAdd"))
	script := strings.Replace(string(source), "-- GENERATED FUNCTIONS", arity+position+addition, 1)
	path := artifact(t, "Flight.lean", script)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	log := testCommand(t, exec.CommandContext(ctx, "lean", "-DwarningAsError=true", path))
	artifact(t, "flight.log", log)
	const axioms = `'arity_spec' depends on axioms: [propext, Classical.choice, Quot.sound]
'position_spec' depends on axioms: [propext, Classical.choice, Quot.sound]
'add_checked' depends on axioms: [propext, Classical.choice, Quot.sound]`
	if strings.TrimSpace(log) != axioms {
		t.Fatalf("unexpected axiom report: %s", log)
	}
	t.Log(log)
}

func TestFlightCasts(t *testing.T) {
	src := flightSource(t, "../sequence/index.go", "Position")
	got, err := flightIntSource(src)
	if err != nil || strings.Contains(got, "int64") {
		t.Fatal(got, err)
	}
	for _, body := range []string{"int(int32(x))", "int(uint64(x))", "f(x)", "missing"} {
		_, err := flightIntSource("package main;func f(x int)int{return " + body + "}")
		if err == nil {
			t.Fatalf("admitted %s", body)
		}
	}
}
