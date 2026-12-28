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
	owner, signature, callback := strings.Cut(decl.signature, ":")
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if !callback {
			sig := *fn
			sig.Body = nil
			if readText(&sig) == decl.signature {
				matches = append(matches, fn.Body)
			}
		} else if fn.Recv == nil && fn.Name.Name == owner {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.FuncLit); ok && readText(lit.Type) == signature {
					matches = append(matches, lit.Body)
				}
				return true
			})
		}
	}
	if len(matches) != 1 || matches[0] == nil {
		t.Fatalf("expected one %s in %s", decl.signature, decl.file)
	}
	return matches[0]
}

func readSource(t *testing.T) string {
	t.Helper()
	model, err := os.ReadFile("testdata/flight/Storage.lean")
	if err != nil {
		t.Fatal(err)
	}
	var defs strings.Builder
	emit := func(decl readDecl, run string) {
		fmt.Fprintf(&defs, "def %s := %sdo\n", decl.lean, run)
		if err := readBlock(&defs, decl.body(t).List, "  "); err != nil {
			t.Fatalf("%s: %v", decl.signature, err)
		}
		defs.WriteString("\n")
	}
	for _, decl := range readDecls {
		emit(decl, "")
	}
	for _, decl := range boxDecls {
		emit(decl, "Id.run ")
	}
	const marker = "-- GENERATED READS"
	if bytes.Count(model, []byte(marker)) != 1 {
		t.Fatal("expected exactly one insertion point for Go reads")
	}
	return strings.Replace(string(model), marker, defs.String(), 1)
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
		case *ast.AssignStmt:
			if readText(s) == "out := makeBox(value)" {
				fmt.Fprintf(out, "%slet out := makeBox value\n", indent)
				continue
			}
			if s.Tok != token.DEFINE || len(s.Lhs) != 2 || len(s.Rhs) != 1 {
				break
			}
			names := readText(s.Lhs[0]) + ", " + readText(s.Lhs[1])
			switch names {
			case "position, ok", "value, ok", "value, present", "option, ok":
				rhs, err := readExpr(s.Rhs[0])
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "%slet (%s) := %s\n", indent, names, rhs)
				continue
			}
		case *ast.DeclStmt:
			if readText(s) == "var zero T" {
				fmt.Fprintf(out, "%slet zero : T := default\n", indent)
				continue
			}
		case *ast.IfStmt:
			if s.Init != nil || s.Else != nil {
				break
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
			return readBlock(out, stmts[i+1:], indent+"  ")
		case *ast.ReturnStmt:
			if i+1 != len(stmts) || len(s.Results) == 0 {
				break
			}
			var values []string
			for _, expr := range s.Results {
				v, err := readExpr(expr)
				if err != nil {
					return err
				}
				values = append(values, v)
			}
			fmt.Fprintf(out, "%sreturn (%s)\n", indent, strings.Join(values, ", "))
			return nil
		}
		return fmt.Errorf("unsupported statement: %s", readText(stmt))
	}
	return fmt.Errorf("expected return")
}

// Only these fields and calls have semantics in Storage.lean. In particular
// there are no arbitrary host calls or unchecked indexing primitives.
var readCalls = map[string]string{
	"Position": "positionRun", "sequence.Position": "positionRun", "sequence.At": "seqAt",
	"a.flat.At": "flatAt a.flat", "a.chunks.At": "chunkAt a.chunks", "a.values.At": "hybridAt a.values",
	"s.base.At": "typedAt s.base", "a.storage.At": "dispatch typedAt viewAt a.storage",
	"array.At": "arrayRead array", "object.NewSome": "newSome", "presentElement": "presentElement",
}

func readExpr(expr ast.Expr) (string, error) {
	text := readText(expr)
	switch text {
	case "v", "index", "position", "ok", "true", "false", "zero", "value", "elements", "present",
		"a.elements", "a.Elements", "a.chunked", "a.length", "a.blocks", "s.length", "s.offset":
		return text, nil
	case "P(&out)":
		return "some (false, out)", nil // non-null primitive box, modulo address
	case "Integer{Value: v}":
		return ".integer v", nil
	case "Float{Value: v}":
		return ".float v", nil
	case "Float32{Value: v}":
		return ".float32 v", nil
	case "types.U8":
		return ".u8", nil
	case "fixedint.FromInt64(int64(v))":
		return "fromInt64 v.toUInt64.toInt64", nil
	case "n < 0":
		return "n < 0", nil
	case "uint64(n)":
		return "n.toUInt64", nil
	case "-uint64(n)":
		return "(-n.toUInt64)", nil
	case "nil":
		return "none", nil
	case "option":
		return ".ptr option", nil
	case "a.storage != nil":
		return "a.storage.isSome", nil
	case "value == nil":
		return "value.isNone", nil
	case "value.Type() == NULL_OBJ":
		return "(← isNull value)", nil
	case "len(elements)":
		return "elements.length", nil
	case "a.box(value)":
		return "a.box value", nil
	case "&object.Option{}":
		return ".ptr (some {})", nil
	case `runtimeError("collection lookup found a legacy null or nil payload; store an explicit Option or non-null value")`:
		return ".legacyError", nil
	}
	switch e := expr.(type) {
	case *ast.CallExpr:
		if e.Ellipsis.IsValid() {
			break
		}
		if readText(e.Fun) == "int64" && len(e.Args) == 1 {
			// Only these signed index expressions are already 64-bit.
			switch readText(e.Args[0]) {
			case "index", "position", "s.offset + position", "position + s.offset":
				return readExpr(e.Args[0])
			}
		}
		if call, ok := readCalls[readText(e.Fun)]; ok {
			for _, arg := range e.Args {
				x, err := readExpr(arg)
				if err != nil {
					return "", err
				}
				call += " " + x
			}
			return "(← " + call + ")", nil
		}
	case *ast.IndexExpr:
		return readBinary("(← load %s %s)", e.X, e.Index)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD:
			return readBinary("(Go.wrap (%s + %s))", e.X, e.Y)
		case token.LOR:
			return readBinary("(← (if %s then some true else do return %s))", e.X, e.Y)
		case token.QUO, token.REM:
			if readText(e.Y) == "BlockSize" && arraystore.BlockSize > 0 {
				op := map[token.Token]string{token.QUO: "tdiv", token.REM: "tmod"}[e.Op]
				x, err := readExpr(e.X)
				return "(Int." + op + " " + x + " " + strconv.Itoa(arraystore.BlockSize) + ")", err
			}
		}
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			x, err := readExpr(e.X)
			return "(!" + x + ")", err
		}
		if lit, ok := e.X.(*ast.CompositeLit); ok && e.Op == token.AND && readText(lit.Type) == "Option" {
			return readFields("some ", lit, "value", "present")
		}
	case *ast.CompositeLit:
		switch readText(e.Type) {
		case "Value":
			return readFields("", e, "hi", "lo", "negative")
		case "FixedInteger":
			return readFields(".fixed ", e, "value", "descriptor")
		}
	}
	return "", fmt.Errorf("unsupported expression: %s", text)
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
