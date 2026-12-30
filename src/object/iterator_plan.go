package object

// IteratorPlan is an immutable, replayable lazy computation. A traversal
// creates fresh cursors, but stored callbacks retain their captured cells.
type IteratorPlan struct {
	source Iterable
	stage  iteratorStage
}

type iteratorStage func(input Iterator, expansionDepth int) Iterator
type IteratorTransform func(Object) (Object, bool)

func NewIteratorPlan(source Iterable) *IteratorPlan {
	return &IteratorPlan{source: source}
}
func (p *IteratorPlan) Type() ObjectType { return "ITERATOR" }
func (p *IteratorPlan) Inspect() string  { return "<Iterator>" }
func (p *IteratorPlan) Transform(fn IteratorTransform) *IteratorPlan {
	return &IteratorPlan{source: p, stage: func(input Iterator, _ int) Iterator { return &transformCursor{input: input, fn: fn} }}
}
func (p *IteratorPlan) Take(n int64) *IteratorPlan {
	return &IteratorPlan{source: p, stage: func(input Iterator, _ int) Iterator { return &takeCursor{input: input, remaining: n} }}
}
func (p *IteratorPlan) Iterator() Iterator { return p.cursor(0) }

func (p *IteratorPlan) cursor(expansionDepth int) Iterator {
	// Flatten the immutable chain iteratively, avoiding recursive construction
	// of a cursor for each nested plan.
	var stages []iteratorStage
	var source Iterable = p
	for {
		next, ok := source.(*IteratorPlan)
		if !ok {
			break
		}
		if next.stage != nil {
			stages = append(stages, next.stage)
		}
		source = next.source
	}
	cursor := source.Iterator()
	for i := len(stages) - 1; i >= 0; i-- {
		cursor = stages[i](cursor, expansionDepth)
	}
	return cursor
}

type transformCursor struct {
	input Iterator
	fn    IteratorTransform
	done  bool
}

func (c *transformCursor) Next() (Object, bool) {
	if c.done {
		return nil, false
	}
	for {
		value, more := c.input.Next()
		if !more {
			c.done = true
			return nil, false
		}
		if value.Type() == ERROR_OBJ {
			c.done = true
			return value, true
		}
		out, keep := c.fn(value)
		if !keep {
			continue
		}
		if out.Type() == ERROR_OBJ {
			c.done = true
		}
		return out, true
	}
}

type takeCursor struct {
	input     Iterator
	remaining int64
}

func (c *takeCursor) Next() (Object, bool) {
	if c.remaining <= 0 {
		return nil, false
	}
	value, more := c.input.Next()
	if !more {
		c.remaining = 0
		return nil, false
	}
	c.remaining--
	if value.Type() == ERROR_OBJ {
		c.remaining = 0
	}
	return value, true
}
