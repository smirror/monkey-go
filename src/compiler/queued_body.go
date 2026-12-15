package compiler

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) selectQueuedModule(id types.ID) {
	c.moduleID = id
	c.methodSlots, c.genericTemplates = c.entryMethods, c.entryTemplates
	if unit := c.modules[id]; unit != nil {
		c.methodSlots, c.genericTemplates = unit.methods, unit.templates
	}
}

func (c *compiler) compileQueuedBody(q queuedFunction) {
	for _, p := range q.params {
		if _, ok := c.allocateSlot(p); !ok {
			return
		}
	}
	for _, id := range q.captures {
		if c.program.Slots >= bytecode.MaxSlots {
			c.fail(q.node, "capture slot limit exceeded")
			return
		}
		c.slots[id] = c.program.Slots
		c.program.Slots++
	}
	if q.expr != nil {
		c.expression(q.expr)
	} else {
		c.block(q.body)
	}
}
