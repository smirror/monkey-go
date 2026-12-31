package engine

import (
	"fmt"
	"hash/crc32"
	"maps"
	"monkey-go/src/bytecode"
	"monkey-go/src/typecheck"
	"runtime"
	"slices"
	"sync"
)

// Caches never cross a process or binary boundary. Version the compiler's
// edit schema separately from the instruction encoding and embedded library.
type editKey struct {
	entry, target, configuration string
	compiler, encoding           uint16
	library                      uint32
}

var editLibrary = sync.OnceValue(func() uint32 {
	h := crc32.NewIEEE()
	for _, key := range slices.Sorted(maps.Keys(standardSources)) {
		_, _ = fmt.Fprintf(h, "%q:%q;", key, standardSources[key])
	}
	return h.Sum32()
})

func currentEditKey(req EditRequest) editKey {
	return editKey{req.Entry, runtime.GOOS + "/" + runtime.GOARCH + "/vm", req.Configuration, 1, bytecode.Version, editLibrary()}
}

type editImage struct {
	key                    editKey
	units                  map[modulePath]*editUnit
	order                  []string
	root                   *typecheck.Result
	modules                []CheckedModuleSnapshot
	sourceBytes            int
	exactOnly, uncacheable bool
}

func (s *EditChecker) candidate(key editKey, stats *EditWork) *editImage {
	switch {
	case s.last == nil:
		stats.Fallback = "cold"
	case s.last.key != key:
		stats.Fallback = "build key changed"
	case !s.last.intact():
		stats.Fallback = "damaged snapshot"
		s.last = nil
	default:
		return s.last
	}
	return nil
}

// Only opaque graphs use the all-or-nothing fast path. Embedded modules
// are already covered by the build key; user files cannot override them.
func (i *editImage) unchanged(files map[string]string) bool {
	for path, unit := range i.units {
		if _, embedded := standardSources[path]; embedded {
			continue
		}
		if text, ok := files[string(path)]; !ok || text != unit.text {
			return false
		}
	}
	return true
}

// Detect accidental changes to the retained manifest. Compiler-owned ASTs
// and layouts are immutable. Never use this checksum to certify a hit.
func (p *editPass) seal() {
	for path, u := range p.next.units {
		if p.previous(path) != u {
			u.checksum = u.digest()
		}
	}
}

func (u *editUnit) digest() uint32 {
	sum := crc32.ChecksumIEEE([]byte(u.text))
	for _, dep := range u.imports {
		sum = crc32.Update(sum, crc32.IEEETable, []byte(dep.literal))
	}
	return sum
}

func (i *editImage) intact() bool {
	if i.root == nil || i.root.Analysis == nil {
		return false
	}
	if len(i.order) != len(i.units) || len(i.order) != len(i.modules)+1 {
		return false
	}
	for index, name := range i.order {
		if !i.validUnit(index, modulePath(name)) {
			return false
		}
	}
	return true
}

func (i *editImage) validUnit(index int, path modulePath) bool {
	u := i.units[path]
	if u == nil || u.checksum != u.digest() {
		return false
	}
	for _, dep := range u.imports {
		if !i.validImport(dep) {
			return false
		}
	}
	if index == len(i.modules) {
		return string(path) == i.key.entry && u.plan == nil
	}
	return u.matches(i.modules[index], path)
}

func (u *editUnit) matches(m CheckedModuleSnapshot, path modulePath) bool {
	if u.plan == nil {
		return false
	}
	if m.Checked == nil || m.Layout == nil {
		return false
	}
	return m.Layout.ModulePath() == string(path) && u.plan.layout == m.Layout && u.plan.checked == m.Checked
}

func (i *editImage) validImport(dep editImport) bool {
	if dep.layout == nil {
		return false
	}
	target := i.units[modulePath(dep.layout.ModulePath())]
	return target != nil && target.plan != nil && target.plan.layout == dep.layout
}
