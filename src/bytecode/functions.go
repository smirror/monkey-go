package bytecode

import (
	"fmt"
	"monkey-go/src/types"
	"sort"
)

// Function is a statically addressed, immutable code region. End is exclusive.
// Parameters occupy slots [0, Arity); each invocation gets independent slots.
type Function struct {
	Display   string
	Signature *types.Type // checked closure type for nominal wrapping
	Entry     uint32
	End       uint32
	Slots     uint32
	Arity     uint32
	Captures  []uint32 // source slots at the closure creation site
	ByName    []bool   // parameter evaluation modes; nil means all eager
	Thunk     bool
	Template  uint32 // 1-based template identity for specialized code
}

func (fn Function) validSignature() bool {
	if fn.Signature == nil {
		return true
	}
	if fn.Signature.Kind() != types.Function || !types.Concrete(fn.Signature) {
		return false
	}
	params := fn.Signature.Parameters()
	if len(params) != int(fn.Arity) || fn.Thunk {
		return false
	}
	for i, p := range params {
		if p.ByName != (len(fn.ByName) != 0 && fn.ByName[i]) {
			return false
		}
	}
	return true
}

func (p *Program) validateFunctions(count int) error {
	if err := p.validateTemplates(); err != nil {
		return err
	}
	if len(p.Functions) > MaxSlots {
		return fmt.Errorf("function table limit exceeded")
	}
	var previousEnd uint32
	for _, fn := range p.Functions {
		if fn.Entry == 0 || fn.Entry <= previousEnd || fn.End <= fn.Entry ||
			uint64(fn.End) >= uint64(count) || fn.Arity > fn.Slots || fn.Slots > MaxSlots ||
			uint64(fn.Arity)+uint64(len(fn.Captures)) > uint64(fn.Slots) ||
			(len(fn.ByName) != 0 && uint64(len(fn.ByName)) != uint64(fn.Arity)) ||
			(fn.Thunk && fn.Arity != 0) {
			return fmt.Errorf("invalid function code region or frame layout")
		}
		if !fn.validSignature() {
			return fmt.Errorf("invalid function signature")
		}
		if fn.Template != 0 {
			if uint64(fn.Template) > uint64(len(p.Templates)) || fn.Thunk || len(fn.Captures) != len(p.Templates[fn.Template-1].Captures) {
				return fmt.Errorf("invalid specialized function template")
			}
		}
		skip, err := Decode(p.Code, int(fn.Entry)-1)
		if err != nil || skip.Op != Jump || skip.Arg != fn.End {
			return fmt.Errorf("function region requires a root jump over its body")
		}
		last, err := Decode(p.Code, int(fn.End)-1)
		if err != nil || last.Op != Return {
			return fmt.Errorf("function region must end with Return")
		}
		previousEnd = fn.End
	}
	return nil
}

func (p *Program) functionAt(pc int) int {
	i := sort.Search(len(p.Functions), func(i int) bool { return uint64(p.Functions[i].End) > uint64(pc) })
	if i < len(p.Functions) && uint64(p.Functions[i].Entry) <= uint64(pc) {
		return i
	}
	return -1
}

func (p *Program) slotLimit(pc int) uint32 {
	if i := p.functionAt(pc); i >= 0 {
		return p.Functions[i].Slots
	}
	return p.Slots
}

func (p *Program) validateJumpRegion(from, to int) error {
	if p.matchesInstruction(to-1, OpDefer, 0) {
		return fmt.Errorf("jump bypasses defer prefix")
	}
	if p.functionAt(from) != p.functionAt(to) {
		return fmt.Errorf("jump crosses function boundary")
	}
	if p.moduleAt(from) != p.moduleAt(to) {
		return fmt.Errorf("jump crosses module boundary")
	}
	return nil
}
