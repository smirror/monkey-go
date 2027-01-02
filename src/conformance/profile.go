package conformance

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"maps"
	"slices"
)

// FixedInputs grants only virtual capabilities. Nil Stdin and Clock deny
// those capabilities; a non-nil empty stream grants immediate EOF.
type FixedInputs struct {
	Args        []string
	Stdin       *string
	Files       map[string]string
	Read, Write bool
	Clock       *int64
}

// Profile owns an immutable snapshot, not a live grant or a session.
type Profile struct{ inputs FixedInputs }

func NewProfile(in FixedInputs) Profile {
	in.Args = slices.Clone(in.Args)
	in.Files = maps.Clone(in.Files)
	if in.Stdin != nil {
		in.Stdin = new(*in.Stdin)
	}
	if in.Clock != nil {
		in.Clock = new(*in.Clock)
	}
	return Profile{inputs: in}
}

// InputKey is the fixed-input component of a selection key, not a verdict
// about reuse. Lengths preserve arbitrary bytes (including non-UTF-8 files).
func (p Profile) InputKey() string {
	in := p.inputs
	h := sha256.New()
	h.Write([]byte("monkey-fixed-v1"))
	put := func(s string) {
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(s))))
		h.Write([]byte(s))
	}
	var flags [4]byte
	for i, enabled := range [...]bool{in.Read, in.Write, in.Stdin != nil, in.Clock != nil} {
		if enabled {
			flags[i] = 1
		}
	}
	h.Write(flags[:])
	if in.Stdin != nil {
		put(*in.Stdin)
	}
	if in.Clock != nil {
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(*in.Clock)))
	}
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(in.Args))))
	for _, arg := range in.Args {
		put(arg)
	}
	for _, name := range slices.Sorted(maps.Keys(in.Files)) {
		put(name)
		put(in.Files[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}
