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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Isolate a closed set of declarations. No package state is available.
func flightSource(t *testing.T, path string, names []string) string {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	hasMath := importsMath(f)
	isolateFlightFunctions(t, fs, f, names)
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

func isolateFlightFunctions(t *testing.T, fs *token.FileSet, f *ast.File, names []string) {
	t.Helper()
	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		fn, ok := d.(*ast.FuncDecl)
		return !ok || fn.Recv != nil || !slices.Contains(names, fn.Name.Name)
	})
	if len(f.Decls) != len(names) {
		t.Fatalf("expected %v in %s", names, fs.Position(f.Package))
	}
	f.Imports = nil
	f.Name.Name = "main"
	for _, d := range f.Decls {
		fn := d.(*ast.FuncDecl)
		if fn.Name.Name == "At" {
			specializeLookup(t, fs, f, fn)
		}
	}
}

// Check At<int64> before changing only uses of its bound type parameter.
func specializeLookup(t *testing.T, fs *token.FileSet, f *ast.File, fn *ast.FuncDecl) {
	t.Helper()
	info := &types.Info{Uses: make(map[*ast.Ident]types.Object)}
	cfg := &types.Config{Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check("main", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	sig := pkg.Scope().Lookup(fn.Name.Name).Type().(*types.Signature)
	if sig.TypeParams().Len() != 1 {
		t.Fatal("expected one element type in At")
	}
	if _, err := types.Instantiate(nil, sig, []types.Type{types.Typ[types.Int64]}, true); err != nil {
		t.Fatal(err)
	}
	param := sig.TypeParams().At(0).Obj()
	for id, obj := range info.Uses {
		if obj == param {
			id.Name = "int64"
		}
	}
	fn.Type.TypeParams = nil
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
// int and int64 preserve every value. Keep len and Position as calls.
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
		switch {
		case lookupCall(info, call.Fun):
			continue
		case !info.Types[call.Fun].IsType(), len(call.Args) != 1:
			return fmt.Errorf("unsupported call at %v", fs.Position(call.Pos()))
		case !flightInt(tv.Type), !flightInt(info.TypeOf(call.Args[0])):
			return fmt.Errorf("cast changes the input domain at %v", fs.Position(call.Pos()))
		}
		// Keep the parentheses and the original offsets of nested casts.
		start, end := fs.Position(call.Fun.Pos()).Offset, fs.Position(call.Fun.End()).Offset
		copy(src[start:end], strings.Repeat(" ", end-start))
	}
	return nil
}

func lookupCall(info *types.Info, expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	obj := info.Uses[id]
	if obj == types.Universe.Lookup("len") {
		return true
	}
	fn, ok := obj.(*types.Func)
	return ok && fn.Name() == "Position"
}

func flightInt(typ types.Type) bool {
	return typ == types.Typ[types.Int] || typ == types.Typ[types.Int64]
}

func flightProgram(t *testing.T, name, path string, names []string) string {
	t.Helper()
	tool := os.Getenv("MONKEY_TEST_GOTOLHL")
	if tool == "" {
		t.Skip("requires pinned gotolhl and Go.Semantics.Interp")
	}
	if strconv.IntSize != 64 {
		t.Fatal("the Flight Go model requires 64-bit int")
	}
	normalized, err := flightIntSource(flightSource(t, path, names))
	if err != nil {
		t.Fatal(err)
	}
	input := artifact(t, name+".go", normalized)
	out := testCommand(t, exec.CommandContext(t.Context(), tool, input))
	var definitions []string
	if err := json.Unmarshal([]byte(out), &definitions); err != nil {
		t.Fatal(err)
	}
	if len(definitions) != len(names) {
		t.Fatalf("expected %d translated definitions in %s", len(names), input)
	}
	return fmt.Sprintf("def %s : Go.Program := ⟨[\n%s]⟩\n", name, strings.Join(definitions, ",\n"))
}

func TestFlightGo(t *testing.T) {
	arity := flightProgram(t, "arity", "../typecheck/calls.go", []string{"validArity"})
	position := flightProgram(t, "position", "../sequence/index.go", []string{"Position", "At"})
	addition := flightProgram(t, "addition", "../evaluator/checked_i64.go", []string{"checkedAdd"})
	source, err := os.ReadFile("testdata/flight/Properties.lean")
	if err != nil {
		t.Fatal(err)
	}
	script := strings.Replace(string(source), "-- GENERATED FUNCTIONS", arity+position+addition, 1)
	path := artifact(t, "Flight.lean", script+readSource(t))
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	log := testCommand(t, exec.CommandContext(ctx, "lean", "-DwarningAsError=true", path))
	artifact(t, "flight.log", log)
	const axioms = `'arity_spec' depends on axioms: [propext, Classical.choice, Quot.sound]
'position_spec' depends on axioms: [propext, Classical.choice, Quot.sound]
'add_checked' depends on axioms: [propext, Classical.choice, Quot.sound]
'lookup_checked' depends on axioms: [propext, Classical.choice, Quot.sound]
'Reads.boxes_checked' depends on axioms: [propext, Quot.sound]
'Reads.object_checked' depends on axioms: [propext, Classical.choice, Quot.sound]
'Reads.array_checked' depends on axioms: [propext, Classical.choice, Quot.sound]
'Reads.newSome_checked' depends on axioms: [propext]
'Reads.lookup_checked' depends on axioms: [propext, Classical.choice, Quot.sound]`
	if strings.TrimSpace(log) != axioms {
		t.Fatalf("unexpected axiom report: %s", log)
	}
	t.Log(log)
}

func TestFlightLookupSource(t *testing.T) {
	src := flightSource(t, "../sequence/index.go", []string{"Position", "At"})
	got, err := flightIntSource(src)
	if err != nil || strings.Contains(got, "int64") {
		t.Fatal(got, err)
	}
	for _, part := range []string{"func At(elements []int, index int) (int, bool)", "Position(len(elements), index)", "var zero int"} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %s in %s", part, got)
		}
	}
}

func TestFlightCasts(t *testing.T) {
	for _, body := range []string{"int(int32(x))", "int(uint64(x))", "f(x)", "missing", "cap([]int{x})"} {
		_, err := flightIntSource("package main;func f(x int)int{return " + body + "}")
		if err == nil {
			t.Fatalf("admitted %s", body)
		}
	}
}
