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

//go:embed stdlib/search.mk
var searchSource string

//go:embed stdlib/seq.mk
var sequenceSource string

//go:embed stdlib/option.mk
var optionSource string

//go:embed stdlib/bytes.mk
var bytesSource string

//go:embed stdlib/csv.mk
var csvSource string

//go:embed stdlib/fs.mk
var fsSource string

//go:embed stdlib/host.mk
var hostSource string

//go:embed stdlib/json.mk
var jsonSource string

//go:embed stdlib/math.mk
var mathSource string

//go:embed stdlib/regex.mk
var regexSource string

//go:embed stdlib/result.mk
var resultSource string

//go:embed stdlib/test.mk
var testSource string

//go:embed stdlib/time.mk
var timeSource string

func moduleTypeState(name modulePath) *typecheck.State {
	signatures := make(map[string]*types.Type)
	for fn := range builtin.ModuleFunctions(string(name), fileio.Access{}) {
		signatures[fn.Name] = fn.Signature
	}
	return typecheck.NewModuleState(evaluator.BuiltinNames(), signatures)
}

// A colon cannot occur in a host module path. Keep logical names exact,
// independent of the importer, working directory and host filesystem.
var standardSources = map[modulePath]string{
	"std:bytes":  bytesSource,
	"std:csv":    csvSource,
	"std:fs":     fsSource,
	"std:host":   hostSource,
	"std:json":   jsonSource,
	"std:math":   mathSource,
	"std:option": optionSource,
	"std:regex":  regexSource,
	"std:result": resultSource,
	"std:search": searchSource,
	"std:seq":    sequenceSource,
	"std:test":   testSource,
	"std:time":   timeSource,
}

func (o ModuleOptions) resolve(importer modulePath, name string) (modulePath, error) {
	if strings.HasPrefix(name, "std:") {
		if _, ok := standardSources[modulePath(name)]; !ok {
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
	if source, ok := standardSources[name]; ok {
		return source, ""
	}
	return o.Source.ReadText(string(name))
}
