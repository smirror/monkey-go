package engine

import (
	_ "embed"
	"fmt"
	"strings"

	"monkey-go/src/fileio"
)

//go:embed stdlib/seq.mk
var sequenceSource string

//go:embed stdlib/option.mk
var optionSource string

// A colon cannot occur in a host module path. Keep logical names exact,
// independent of the importer, working directory and host filesystem.
func standardSource(name modulePath) (string, bool) {
	switch name {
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
