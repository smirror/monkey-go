// Package derive generates checked Monkey source from one in-memory module.
// It is an explicit build step, not a runtime reflection or macro facility.
package derive

import (
	"cmp"
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"regexp"
	"slices"
)

// Schema supplies only schema.mk. Use the same value as the ModuleSource
// when checking or running the generated entry.
type Schema string

func (s Schema) ReadText(name string) (string, fileio.Failure) {
	if name != "schema.mk" {
		return "", fileio.NotFound
	}
	return string(s), ""
}

// Info contains only checked public layouts. Follow Fields, Variants and
// Arguments on Root; compare NominalIdentity within this snapshot only.
// Methods are receiver-specialized and exclude the self parameter.
type Info struct {
	Root       *types.Type
	Methods    []types.ModuleMethod
	Definition token.Span
}

func (s Schema) Inspect(name string) (Info, []diagnostic.Diagnostic) {
	return inspect(engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: s}), name)
}

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]{0,63}$`)

func reject(site token.Span, message string) []diagnostic.Diagnostic {
	return []diagnostic.Diagnostic{{Kind: "derive", Span: site, Message: message}}
}

func inspect(session *engine.TypeSession, name string) (Info, []diagnostic.Diagnostic) {
	checked := session.AnalyzeModule("schema.mk")
	if len(checked.Diagnostics) != 0 {
		return Info{}, checked.Diagnostics
	}
	modules := session.CheckedModules() // dependencies before importers
	layout := modules[len(modules)-1].Layout
	site := exportSite(session.ModuleExports(layout), name, checked.Analysis.Program.Span())
	root := publicRoot(layout, name)
	if root == nil {
		return Info{}, reject(site, "expected a public closed struct or enum in schema.mk")
	}
	v := visitor{layout: layout, methods: layout.PublicModuleMembers().Methods, seen: make(map[types.ID]bool)}
	// Public members are collected from maps. Never use allocation IDs as a sort key.
	slices.SortFunc(v.methods, func(a, b types.ModuleMethod) int { return cmp.Compare(a.Name, b.Name) })
	if err := v.visit(root, 0); err != nil {
		return Info{}, reject(site, err.Error())
	}
	return Info{Root: root, Methods: v.bound, Definition: site}, nil
}

func exportSite(exports []engine.ModuleExport, name string, fallback token.Span) token.Span {
	for _, export := range exports {
		if export.Name == name {
			return export.Definition
		}
	}
	return fallback
}

func publicRoot(layout *types.Type, name string) *types.Type {
	entry, ok := layout.ExportedType(name)
	if !ok || !entry.Owned {
		return nil
	}
	if !identifier.MatchString(name) {
		return nil
	}
	switch entry.Closed.Kind() {
	case types.Struct, types.Enum:
		return entry.Closed
	default:
		return nil
	}
}

const (
	maxDepth  = 12
	maxVisits = 256
)

type visitor struct {
	layout         *types.Type
	methods, bound []types.ModuleMethod
	seen           map[types.ID]bool
	visits         int
}

// Check every edge, including phantom arguments and method parameters,
// before publishing any descriptor. Recursive layouts form a graph.
func (v *visitor) visit(t *types.Type, depth int) error {
	v.visits++
	if depth > maxDepth || v.visits > maxVisits {
		return fmt.Errorf("type traversal limit exceeded")
	}
	if v.seen[t.ID()] {
		return nil
	}
	v.seen[t.ID()] = true
	switch t.Kind() {
	case types.Struct, types.Enum:
		return v.visitNominal(t, depth)
	case types.Function:
		return v.visitSignature(t, depth)
	case types.Integer, types.Float, types.Boolean, types.String, types.Unit, types.Array, types.Tuple, types.Option, types.Result:
		return v.visitTypes(t.Arguments(), depth+1)
	default:
		return fmt.Errorf("unsupported or unresolved type in schema")
	}
}

func (v *visitor) visitTypes(list []*types.Type, depth int) error {
	for _, t := range list {
		if err := v.visit(t, depth); err != nil {
			return err
		}
	}
	return nil
}

func (v *visitor) visitSignature(t *types.Type, depth int) error {
	if err := v.visitTypes(t.Arguments(), depth+1); err != nil {
		return err
	}
	for _, p := range t.Parameters() {
		if err := v.visit(p.Type, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (v *visitor) visitNominal(t *types.Type, depth int) error {
	if !v.layout.OwnsExportedNominal(t) {
		return fmt.Errorf("non-public nominal in schema")
	}
	if err := v.visitTypes(t.Arguments(), depth+1); err != nil {
		return err
	}
	if err := v.visitFields(t.Fields(), depth+1); err != nil {
		return err
	}
	if err := v.visitVariants(t.Variants(), depth+1); err != nil {
		return err
	}
	return v.visitMethods(t, depth)
}

func (v *visitor) visitFields(fields []types.Field, depth int) error {
	for _, field := range fields {
		if !identifier.MatchString(field.Name) {
			return fmt.Errorf("unsupported field identifier")
		}
		if err := v.visit(field.Type, depth); err != nil {
			return err
		}
	}
	return nil
}

func (v *visitor) visitVariants(variants []types.Variant, depth int) error {
	for _, variant := range variants {
		v.visits++
		if v.visits > maxVisits {
			return fmt.Errorf("type traversal limit exceeded")
		}
		if err := v.visitTypes(variant.Payload, depth); err != nil {
			return err
		}
	}
	return nil
}

func (v *visitor) visitMethods(t *types.Type, depth int) error {
	for _, m := range v.methods {
		conditions, matches := types.ReceiverConditions(m.Receiver, t)
		if !matches {
			continue
		}
		sig := types.ModuleBoundMethod(m, t)
		if len(conditions) != 0 || sig == nil {
			return fmt.Errorf("expected an unconditional closed method signature")
		}
		v.bound = append(v.bound, types.ModuleMethod{Receiver: t, Name: m.Name, Signature: sig})
		if err := v.visit(sig, depth+1); err != nil {
			return err
		}
	}
	return nil
}
