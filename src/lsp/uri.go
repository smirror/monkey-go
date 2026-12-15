package lsp

import (
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Client URIs identify buffers. Only the CLI can grant a disk root.
func logicalName(root *os.Root, uri string) string {
	if root == nil {
		return uri
	}
	path := filePath(uri)
	if !filepath.IsAbs(path) {
		return ""
	}
	rel, err := filepath.Rel(root.Name(), path)
	if err != nil {
		return ""
	}
	name := filepath.ToSlash(rel)
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
		return ""
	}
	if filepath.Ext(name) != ".mk" {
		return ""
	}
	return name
}

func filePath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	if u.Host != "" || u.User != nil {
		return ""
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	path := u.Path
	if runtime.GOOS == "windows" {
		path = strings.TrimPrefix(path, "/")
	}
	path = filepath.FromSlash(path)
	return filepath.Clean(path)
}

func fileURI(path string) string {
	path = filepath.ToSlash(path)
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
