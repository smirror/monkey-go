package fileio

import (
	"path"
	"strings"
)

// Virtual borrows a session-private map of regular files. Values hold raw
// bytes. Directories are implicit in the initial paths; there is no OS root.
type Virtual struct {
	Files   map[string]string
	Observe func(operation, name, data string, failure Failure)
}

func (v *Virtual) Access(read, write bool) Access {
	return Access{virtual: v, Read: read, Write: write}
}

// CheckByteWrite records attempts rejected before array conversion. Permission
// takes precedence over size. Other attempts are observed in WriteBytes.
func (a Access) CheckByteWrite(name string, size int) Failure {
	var failure Failure
	switch {
	case !a.granted(a.Write):
		failure = Denied
	case size > MaxBinaryBytes:
		failure = TooLarge
	default:
		return ""
	}
	a.record("writeBytes", name, "", failure)
	return failure
}

func (a Access) record(op, name, data string, failure Failure) {
	if v := a.virtual; v != nil && v.Observe != nil {
		v.Observe(op, name, data, failure)
	}
}

func (v *Virtual) directory(name string) bool {
	if name == "." {
		return true
	}
	for file := range v.Files {
		if strings.HasPrefix(file, name+"/") {
			return true
		}
	}
	return false
}

func (v *Virtual) read(name string, limit int64) ([]byte, Failure) {
	data, ok := v.Files[name]
	if !ok && v.directory(name) {
		return nil, NotRegular
	}
	if !ok {
		return nil, NotFound
	}
	if int64(len(data)) > limit {
		return nil, TooLarge
	}
	return []byte(data), ""
}

func (v *Virtual) write(name, data string) (int, Failure) {
	if v.directory(name) {
		return 0, NotRegular
	}
	if !v.directory(path.Dir(name)) {
		return 0, NotFound
	}
	if v.Files == nil {
		v.Files = make(map[string]string)
	}
	v.Files[name] = data
	return len(data), ""
}
