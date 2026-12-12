package bytecode

import (
	"fmt"
	"sort"
)

// Function is a statically addressed, immutable code region. End is exclusive.
// Parameters occupy slots [0, Arity); each invocation gets independent slots.
type Function struct {
	Entry uint32
	End uint32
	Slots uint32
	Arity uint32
}

func(p *Program) validateFunctions(count int)error{
	if len(p.Functions)>MaxSlots{return fmt.Errorf("function table limit exceeded")}
	var previousEnd uint32
	for _,fn:=range p.Functions{
		if fn.Entry==0||fn.Entry<=previousEnd||fn.End<=fn.Entry||
			uint64(fn.End)>=uint64(count)||fn.Arity>fn.Slots||fn.Slots>MaxSlots{
			return fmt.Errorf("invalid function code region or frame layout")
		}
		skip,err:=Decode(p.Code,int(fn.Entry)-1)
		if err!=nil||skip.Op!=Jump||skip.Arg!=fn.End{
			return fmt.Errorf("function region requires a root jump over its body")
		}
		last,err:=Decode(p.Code,int(fn.End)-1)
		if err!=nil||last.Op!=Return{return fmt.Errorf("function region must end with Return")}
		previousEnd=fn.End
	}
	return nil
}

func(p *Program) functionAt(pc int)int{
	i:=sort.Search(len(p.Functions),func(i int)bool{return uint64(p.Functions[i].End)>uint64(pc)})
	if i<len(p.Functions)&&uint64(p.Functions[i].Entry)<=uint64(pc){return i}
	return -1
}

func(p *Program) slotLimit(pc int)uint32{
	if i:=p.functionAt(pc);i>=0{return p.Functions[i].Slots}
	return p.Slots
}

func(p *Program) validateJumpRegion(from,to int)error{
	if p.functionAt(from)!=p.functionAt(to){return fmt.Errorf("jump crosses function boundary")}
	return nil
}
