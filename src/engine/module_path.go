package engine

import (
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"
)

func validModulePath(name string) bool {
	return fs.ValidPath(name) && !strings.ContainsAny(name, "\\\x00:")
}

// Resolve relative to the importing logical source file, not process cwd.
// Normalize before applying the root boundary; ../ is allowed only inside it.
func resolveModulePath(importer modulePath, name string) (modulePath, bool) {
	if !validImportName(name) {
		return "", false
	}
	if importer != "" && !validModulePath(string(importer)) {
		return "", false
	}
	resolved := path.Join(path.Dir(string(importer)), name)
	if !validModulePath(resolved) || path.Ext(resolved) != ".mk" {
		return "", false
	}
	return modulePath(resolved), true
}

func validImportName(name string) bool {
	if name == "" || path.IsAbs(name) {
		return false
	}
	return utf8.ValidString(name) && !strings.ContainsAny(name, "\\\x00:") && path.Ext(name) == ".mk"
}
