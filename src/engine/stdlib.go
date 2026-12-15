package engine

import (
	_ "embed"
	"fmt"
	"strings"

	"monkey-go/src/builtin"
	"monkey-go/src/evaluator"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

//go:embed stdlib/seq.mk
var sequenceSource string

//go:embed stdlib/option.mk
var optionSource string

//go:embed stdlib/bytes.mk
var bytesSource string

//go:embed stdlib/csv.mk
var csvSource string

//go:embed stdlib/json.mk
var jsonSource string

//go:embed stdlib/math.mk
var mathSource string

func moduleTypeState(name modulePath) *typecheck.State {
	signatures := make(map[string]*types.Type)
	for fn := range builtin.StandardFunctions() {
		if fn.Module == string(name) {
			signatures[fn.Name] = fn.Signature
		}
	}
	return typecheck.NewModuleState(evaluator.BuiltinNames(), signatures)
}

// A colon cannot occur in a host module path. Keep logical names exact,
// independent of the importer, working directory and host filesystem.
func standardSource(name modulePath) (string, bool) {
	switch name {
	case "std:bytes":
		return bytesSource, true
	case "std:csv":
		return csvSource, true
	case "std:json":
		return jsonSource, true
	case "std:math":
		return mathSource, true
	case "std:seq":
		return sequenceSource, true
	case "std:option":
		return optionSource, true
	}
	return "", false
}

func (o ModuleOptions) resolve(importer modulePath, name string) (modulePath, error) {
	if strings.HasPrefix(name, "std:") {
		if _, ok := standardSource(modulePath(name)); !ok {
			return "", fmt.Errorf("unknown standard module: %q", name)
		}
		return modulePath(name), nil
	}
	if o.Source == nil {
		return "", fmt.Errorf("module loading is disabled; supply a module source")
	}
	resolved, ok := resolveModulePath(importer, name)
	if !ok {
		return "", fmt.Errorf("invalid module path: %q", name)
	}
	return resolved, nil
}

func (o ModuleOptions) checkedSource(name modulePath) (string, fileio.Failure) {
	if source, ok := standardSource(name); ok {
		return source, ""
	}
	return o.Source.ReadText(string(name))
}
