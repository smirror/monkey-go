package bytecode

import "fmt"

func (p *Program) deferredInvocation(pc int) bool {
	inst, err := Decode(p.Code, pc)
	if err != nil {
		return false
	}
	switch inst.Op {
	case CallValue, Print, CollectionMember:
		return true
	}
	return false
}

// Validate reachable paths after checking all operands and jump boundaries.
// Enter PCs identify scopes (zero is outside any scope); the incoming scope
// at an Enter is its parent. A single linear balance check would miscount
// the additional Leaves on break/continue paths. Return unwinds the frame.
func (p *Program) validateDeferScopes(fn Function) error {
	type edge struct{ pc, scope int }
	incoming := make(map[int]int)
	work := []edge{{int(fn.Entry), 0}}
	for len(work) > 0 {
		e := work[len(work)-1]
		work = work[:len(work)-1]
		if scope, seen := incoming[e.pc]; seen {
			if scope != e.scope {
				return fmt.Errorf("inconsistent defer scope at instruction %d", e.pc)
			}
			continue
		}
		incoming[e.pc] = e.scope
		inst, _ := Decode(p.Code, e.pc)
		switch inst.Op {
		case OpDeferEnter:
			e.scope = e.pc
		case OpDefer, OpDeferLeave:
			if e.scope == 0 {
				return fmt.Errorf("missing defer scope at instruction %d", e.pc)
			}
			if inst.Op == OpDeferLeave {
				e.scope = incoming[e.scope]
			}
		case Jump, JumpBack:
			work = append(work, edge{int(inst.Arg), e.scope})
			continue
		case JumpFalse, JumpTrue, IndexGuard, SliceGuard:
			work = append(work, edge{int(inst.Arg), e.scope})
		case Return, MatchFail:
			continue
		}
		work = append(work, edge{e.pc + 1, e.scope})
	}
	return nil
}
