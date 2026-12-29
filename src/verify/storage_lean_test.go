package verify

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"monkey-go/src/arraystore"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Flight has no methods, interface values or nested slices. Project just the
// read-only fragment used here into Lean's Option monad (none = panic/stuck).
// Match the entire signature, including the receiver. Translate the body, not
// a copy of it in the proof. Keep generics polymorphic, including the Go zero.
type readDecl struct{ file, signature, lean string }

var readDecls = []readDecl{
	{"sequence/index", "func At[T any](elements []T, index int64) (T, bool)", "seqAt (elements : List T) (index : Int) : Option (T × Bool)"},
	{"arraystore/store", "func (a Flat[T]) At(index int64) (T, bool)", "flatAt (a : Flat T) (index : Int) : Option (T × Bool)"},
	{"arraystore/store", "func (a Chunked[T]) At(index int64) (T, bool)", "chunkAt (a : Chunks T) (index : Int) : Option (T × Bool)"},
	{"object/array_storage", "func (a hybrid[T]) At(index int64) (T, bool)", "hybridAt (a : Hybrid T) (index : Int) : Option (T × Bool)"},
	{"object/array_storage", "func (a *typedStorage[T]) At(index int64) (Object, bool)", "typedAt (a : Typed T α) (index : Int) : Option (Obj α × Bool)"},
	{"object/array_slice", "func (s *arraySliceStorage) At(index int64) (Object, bool)", "viewAt (s : View T α) (index : Int) : Option (Obj α × Bool)"},
	{"object/array", "func (a *Array) At(index int64) (Object, bool)", "arrayRead (a : Arr T α) (index : Int) : Option (Obj α × Bool)"},
	{"object/option", "func NewSome(value Object) (*Option, bool)", "newSome (value : Obj α) : Option (Option (Record α) × Bool)"},
	{"builtin/collection_lookup", "func presentElement(value object.Object) object.Object", "presentElement (value : Obj α) : Option (Result α)"},
	{"builtin/collection_lookup", "func arrayAt(array *object.Array, index int64) object.Object", "arrayAt (array : Arr T α) (index : Int) : Option (Result α)"},
}

// For a callback, select the unique function literal with this signature in
// the named constructor. The proof concerns invocation, not installation.
var boxDecls = []readDecl{
	{"object/array_storage", "newBoxedStorage:func(v Object) Object", "identityBox (v : Obj α) : Obj α"},
	{"object/array_storage", "tryPacked:func(value T) Object", "packedBox (makeBox : T → ScalarBox) (value : T) : Obj ScalarBox"},
	{"object/array_storage", "newPackedStorage:func(v int64) Integer", "makeInteger (v : Int64) : ScalarBox"},
	{"object/array_storage", "newPackedStorage:func(v float64) Float", "makeFloat (v : UInt64) : ScalarBox"},
	{"object/array_storage", "newPackedStorage:func(v float32) Float32", "makeFloat32 (v : UInt32) : ScalarBox"},
	{"fixedint/value", "func FromInt64(n int64) Value", "fromInt64 (n : Int64) : Magnitude"},
	{"object/array_storage", "func boxU8Value(v uint8) FixedInteger", "makeByte (v : UInt8) : ScalarBox"},
}

func (decl readDecl) body(t *testing.T) *ast.BlockStmt {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../"+decl.file+".go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var matches []*ast.BlockStmt
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			matches = append(matches, decl.match(fn)...)
		}
	}
	if len(matches) != 1 || matches[0] == nil {
		t.Fatalf("expected one %s in %s", decl.signature, decl.file)
	}
	return matches[0]
}

func (decl readDecl) match(fn *ast.FuncDecl) []*ast.BlockStmt {
	owner, signature, callback := strings.Cut(decl.signature, ":")
	if callback {
		return readCallbacks(fn, owner, signature)
	}
	sig := *fn
	sig.Body = nil
	if readText(&sig) != decl.signature {
		return nil
	}
	return []*ast.BlockStmt{fn.Body}
}

func readCallbacks(fn *ast.FuncDecl, owner, signature string) []*ast.BlockStmt {
	if fn.Recv != nil || fn.Name.Name != owner {
		return nil
	}
	var matches []*ast.BlockStmt
	for n := range ast.Preorder(fn.Body) {
		lit, ok := n.(*ast.FuncLit)
		if ok && readText(lit.Type) == signature {
			matches = append(matches, lit.Body)
		}
	}
	return matches
}

func readSource(t *testing.T) string {
	t.Helper()
	model, err := os.ReadFile("testdata/flight/Storage.lean")
	if err != nil {
		t.Fatal(err)
	}
	var defs strings.Builder
	emitReads(t, &defs, readDecls, "")
	emitReads(t, &defs, boxDecls, "Id.run ")
	const marker = "-- GENERATED READS"
	if bytes.Count(model, []byte(marker)) != 1 {
		t.Fatal("expected exactly one insertion point for Go reads")
	}
	return strings.Replace(string(model), marker, defs.String(), 1)
}

func emitReads(t *testing.T, defs *strings.Builder, decls []readDecl, run string) {
	t.Helper()
	for _, decl := range decls {
		fmt.Fprintf(defs, "def %s := %sdo\n", decl.lean, run)
		if err := readBlock(defs, decl.body(t).List, "  "); err != nil {
			t.Fatalf("%s: %v", decl.signature, err)
		}
		defs.WriteString("\n")
	}
}

func readText(n ast.Node) string {
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), n); err != nil {
		panic(err)
	}
	return b.String()
}

// A branch must itself return. No statement after a return is discarded.
func readBlock(out *strings.Builder, stmts []ast.Stmt, indent string) error {
	for i, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.IfStmt:
			return readBranch(out, s, stmts[i+1:], indent)
		case *ast.ReturnStmt:
			return readReturn(out, s, i+1 == len(stmts), indent)
		}
		binding, err := readBinding(stmt)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%slet %s\n", indent, binding)
	}
	return fmt.Errorf("expected return")
}

func readBranch(out *strings.Builder, s *ast.IfStmt, rest []ast.Stmt, indent string) error {
	if s.Init != nil || s.Else != nil {
		return fmt.Errorf("unsupported branch: %s", readText(s))
	}
	cond, err := readExpr(s.Cond)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%sif %s then\n", indent, cond)
	if err := readBlock(out, s.Body.List, indent+"  "); err != nil {
		return err
	}
	fmt.Fprintf(out, "%selse\n", indent)
	return readBlock(out, rest, indent+"  ")
}

func readReturn(out *strings.Builder, s *ast.ReturnStmt, last bool, indent string) error {
	if !last || len(s.Results) == 0 {
		return fmt.Errorf("expected final return with values: %s", readText(s))
	}
	values, err := readExprs(s.Results)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%sreturn (%s)\n", indent, strings.Join(values, ", "))
	return nil
}

func readBinding(stmt ast.Stmt) (string, error) {
	switch readText(stmt) {
	case "out := makeBox(value)":
		return "out := makeBox value", nil
	case "var zero T":
		return "zero : T := default", nil
	}
	s, ok := stmt.(*ast.AssignStmt)
	if !ok || s.Tok != token.DEFINE {
		return "", fmt.Errorf("unsupported statement: %s", readText(stmt))
	}
	if len(s.Lhs) != 2 || len(s.Rhs) != 1 {
		return "", fmt.Errorf("expected pair binding: %s", readText(s))
	}
	return readPair(s)
}

func readPair(s *ast.AssignStmt) (string, error) {
	names := readText(s.Lhs[0]) + ", " + readText(s.Lhs[1])
	allowed := []string{"position, ok", "value, ok", "value, present", "option, ok"}
	if !slices.Contains(allowed, names) {
		return "", fmt.Errorf("unsupported binding: %s", names)
	}
	rhs, err := readExpr(s.Rhs[0])
	return "(" + names + ") := " + rhs, err
}

// Only these fields and calls have semantics in Storage.lean. In particular
// there are no arbitrary host calls or unchecked indexing primitives.
var readCalls = map[string]string{
	"Position": "positionRun", "sequence.Position": "positionRun", "sequence.At": "seqAt",
	"a.flat.At": "flatAt a.flat", "a.chunks.At": "chunkAt a.chunks", "a.values.At": "hybridAt a.values",
	"s.base.At": "typedAt s.base", "a.storage.At": "dispatch typedAt viewAt a.storage",
	"array.At": "arrayRead array", "object.NewSome": "newSome", "presentElement": "presentElement",
}

// Exact leaf translations are an allowlist, including unchanged identifiers.
var readLeaves = map[string]string{
	"v": "v", "index": "index", "position": "position", "ok": "ok", "zero": "zero",
	"true": "true", "false": "false", "value": "value", "elements": "elements", "present": "present",
	"a.elements": "a.elements", "a.Elements": "a.Elements", "a.chunked": "a.chunked",
	"a.length": "a.length", "a.blocks": "a.blocks", "s.length": "s.length", "s.offset": "s.offset",

	"P(&out)":                      "some (false, out)", // non-null primitive box, modulo address
	"Integer{Value: v}":            ".integer v",
	"Float{Value: v}":              ".float v",
	"Float32{Value: v}":            ".float32 v",
	"types.U8":                     ".u8",
	"fixedint.FromInt64(int64(v))": "fromInt64 v.toUInt64.toInt64",
	"n < 0":                        "n < 0",
	"uint64(n)":                    "n.toUInt64",
	"-uint64(n)":                   "(-n.toUInt64)",

	"nil":                      "none",
	"option":                   ".ptr option",
	"a.storage != nil":         "a.storage.isSome",
	"value == nil":             "value.isNone",
	"value.Type() == NULL_OBJ": "(← isNull value)",
	"len(elements)":            "elements.length",
	"a.box(value)":             "a.box value",
	"&object.Option{}":         ".ptr (some {})",
	`runtimeError("collection lookup found a legacy null or nil payload; store an explicit Option or non-null value")`: ".legacyError",
}

func readExprs(exprs []ast.Expr) ([]string, error) {
	var values []string
	for _, expr := range exprs {
		v, err := readExpr(expr)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}

func readExpr(expr ast.Expr) (string, error) {
	text := readText(expr)
	if leaf, ok := readLeaves[text]; ok {
		return leaf, nil
	}
	switch e := expr.(type) {
	case *ast.CallExpr:
		return readCall(e)
	case *ast.IndexExpr:
		return readBinary("(← load %s %s)", e.X, e.Index)
	case *ast.BinaryExpr:
		return readOperator(e)
	case *ast.UnaryExpr:
		return readUnary(e)
	case *ast.CompositeLit:
		return readLiteral(e)
	}
	return "", fmt.Errorf("unsupported expression: %s", text)
}

func readCall(e *ast.CallExpr) (string, error) {
	if e.Ellipsis.IsValid() {
		return "", fmt.Errorf("unsupported spread: %s", readText(e))
	}
	name := readText(e.Fun)
	if name == "int64" {
		return readIndexCast(e)
	}
	call, ok := readCalls[name]
	if !ok {
		return "", fmt.Errorf("unsupported call: %s", name)
	}
	args, err := readExprs(e.Args)
	return "(← " + call + " " + strings.Join(args, " ") + ")", err
}

func readIndexCast(e *ast.CallExpr) (string, error) {
	// Only these signed index expressions are already 64-bit.
	allowed := []string{"index", "position", "s.offset + position", "position + s.offset"}
	if len(e.Args) != 1 || !slices.Contains(allowed, readText(e.Args[0])) {
		return "", fmt.Errorf("unsupported cast: %s", readText(e))
	}
	return readExpr(e.Args[0])
}

func readOperator(e *ast.BinaryExpr) (string, error) {
	switch e.Op {
	case token.ADD:
		return readBinary("(Go.wrap (%s + %s))", e.X, e.Y)
	case token.LOR:
		return readBinary("(← (if %s then some true else do return %s))", e.X, e.Y)
	case token.QUO, token.REM:
		return readBlockAddress(e)
	}
	return "", fmt.Errorf("unsupported operator: %s", e.Op)
}

func readBlockAddress(e *ast.BinaryExpr) (string, error) {
	if readText(e.Y) != "BlockSize" || arraystore.BlockSize <= 0 {
		return "", fmt.Errorf("unsupported divisor: %s", readText(e.Y))
	}
	op := map[token.Token]string{token.QUO: "tdiv", token.REM: "tmod"}[e.Op]
	x, err := readExpr(e.X)
	return "(Int." + op + " " + x + " " + strconv.Itoa(arraystore.BlockSize) + ")", err
}

func readUnary(e *ast.UnaryExpr) (string, error) {
	if e.Op == token.NOT {
		x, err := readExpr(e.X)
		return "(!" + x + ")", err
	}
	lit, ok := e.X.(*ast.CompositeLit)
	if !ok || e.Op != token.AND {
		return "", fmt.Errorf("unsupported unary expression: %s", readText(e))
	}
	if readText(lit.Type) != "Option" {
		return "", fmt.Errorf("expected Option: %s", readText(lit))
	}
	return readFields("some ", lit, "value", "present")
}

func readLiteral(e *ast.CompositeLit) (string, error) {
	switch readText(e.Type) {
	case "Value":
		return readFields("", e, "hi", "lo", "negative")
	case "FixedInteger":
		return readFields(".fixed ", e, "value", "descriptor")
	}
	return "", fmt.Errorf("unsupported literal: %s", readText(e))
}

func readFields(prefix string, lit *ast.CompositeLit, allowed ...string) (string, error) {
	var fields []string
	for _, elem := range lit.Elts {
		kv, ok := elem.(*ast.KeyValueExpr)
		if !ok || !slices.Contains(allowed, readText(kv.Key)) {
			return "", fmt.Errorf("unsupported field: %s", readText(elem))
		}
		v, err := readExpr(kv.Value)
		if err != nil {
			return "", err
		}
		fields = append(fields, readText(kv.Key)+" := "+v)
	}
	return prefix + "{ " + strings.Join(fields, ", ") + " }", nil
}

func readBinary(pattern string, left, right ast.Expr) (string, error) {
	x, err := readExpr(left)
	if err != nil {
		return "", err
	}
	y, err := readExpr(right)
	return fmt.Sprintf(pattern, x, y), err
}

func TestFlightRejectsUnsupportedBlocks(t *testing.T) {
	for _, body := range []string{
		"return value; return nil",
		"if ok { return value }",
		"if ok { value = nil }; return value",
		"if ok { return value } else { return nil }",
		"value, ok = array.At(index); return value",
		"value, other := array.At(index); return value",
		"value, ok := array.other(index); return value",
	} {
		expr, err := parser.ParseExpr("func() {" + body + "}")
		if err != nil {
			t.Fatal(err)
		}
		stmts := expr.(*ast.FuncLit).Body.List
		if err := readBlock(&strings.Builder{}, stmts, ""); err == nil {
			t.Fatalf("admitted %s", body)
		}
	}
}

func TestFlightReadSource(t *testing.T) {
	artifact(t, "Storage.lean", readSource(t))
	for _, input := range []string{"a.blocks[position/0]", "a.other.At(index)", "value.Inspect()", "int32(index)", "int64(v)", "&Option{other: true}"} {
		expr, err := parser.ParseExpr(input)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readExpr(expr); err == nil {
			t.Fatalf("admitted %s", input)
		}
	}
}
