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

// Function bodies occupy disjoint instruction ranges in PC order.
func (p *Program) collectDeferFunction(pc int, op Opcode, functions *[]int) error {
	switch op {
	case OpDefer:
		if !p.deferredInvocation(pc + 1) {
			return fmt.Errorf("defer requires an immediately following call")
		}
	case OpDeferEnter, OpDeferLeave:
	default:
		return nil
	}
	fn := p.functionAt(pc)
	if fn < 0 {
		return fmt.Errorf("defer requires a function block")
	}
	if n := len(*functions); n == 0 || (*functions)[n-1] != fn {
		*functions = append(*functions, fn)
	}
	return nil
}

type deferEdge struct{ pc, scope int }

// Validate reachable paths after checking all operands and jump boundaries.
// Enter PCs identify scopes (zero is outside any scope); the incoming scope
// at an Enter is its parent. A linear balance check would miscount Leaves
// on break/continue paths. Return unwinds the frame.
func (p *Program) validateDeferScopes(fn Function) error {
	incoming := make(map[int]int)
	work := []deferEdge{{int(fn.Entry), 0}}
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
		if err := e.updateScope(inst.Op, incoming); err != nil {
			return err
		}
		work = e.successors(work, inst)
	}
	return nil
}

func (e *deferEdge) updateScope(op Opcode, incoming map[int]int) error {
	switch op {
	case OpDeferEnter:
		e.scope = e.pc
	case OpDefer, OpDeferLeave:
		if e.scope == 0 {
			return fmt.Errorf("missing defer scope at instruction %d", e.pc)
		}
		if op == OpDeferLeave {
			e.scope = incoming[e.scope]
		}
	}
	return nil
}

func (e deferEdge) successors(work []deferEdge, inst Instruction) []deferEdge {
	switch inst.Op {
	case Jump, JumpBack:
		return append(work, deferEdge{int(inst.Arg), e.scope})
	case JumpFalse, JumpTrue, IndexGuard, SliceGuard:
		work = append(work, deferEdge{int(inst.Arg), e.scope})
	case Return, MatchFail:
		return work
	}
	return append(work, deferEdge{e.pc + 1, e.scope})
}
