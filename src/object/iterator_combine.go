package object

import "monkey-go/src/diagnostic"

// Enumerate starts a new zero-based counter for every traversal.
func (p *IteratorPlan) Enumerate() *IteratorPlan {
	return &IteratorPlan{source: p, stage: func(input Iterator, _ int) Iterator {
		var n enumeration
		return &transformCursor{input: input, fn: n.pair}
	}}
}

type enumeration int64

func (n *enumeration) pair(v Object) (Object, bool) {
	if *n < 0 {
		return &Error{Kind: diagnostic.Runtime, Message: "enumerate index exceeds i64"}, true
	}
	index := &Integer{Value: int64(*n)}
	*n += 1
	return &Tuple{Elements: []Object{index, v}}, true
}

// Zip pulls the left side first. Delay the right cursor until the first
// left value so even a shared, nested plan can be stopped by take(0).
func (p *IteratorPlan) Zip(other *IteratorPlan) *IteratorPlan {
	return &IteratorPlan{source: p, stage: func(left Iterator, depth int) Iterator {
		return &zipCursor{left: left, source: other, depth: depth}
	}}
}

type zipCursor struct {
	left, right Iterator
	source      *IteratorPlan
	depth       int
}

func (c *zipCursor) Next() (Object, bool) {
	if c.left == nil {
		return nil, false
	}
	a, ok := c.left.Next()
	if !ok || a.Type() == ERROR_OBJ {
		c.left = nil
		return a, ok
	}
	if c.right == nil {
		c.right = c.source.cursor(c.depth)
	}
	b, ok := c.right.Next()
	if !ok || b.Type() == ERROR_OBJ {
		c.left = nil
		return b, ok
	}
	return &Tuple{Elements: []Object{a, b}}, true
}

// FlatMap traverses one inner plan at a time. An empty plan advances
// the outer cursor without growing the call stack.
func (p *IteratorPlan) FlatMap(fn func(Object) Object) *IteratorPlan {
	return &IteratorPlan{source: p, stage: func(input Iterator, depth int) Iterator {
		return &flatMapCursor{outer: input, expand: fn, depth: depth}
	}}
}

// A callback can return its own plan through a captured variable. Bound
// active expansions per traversal, independently of how many items pass.
const maxFlatMapDepth = 256

type flatMapCursor struct {
	depth        int
	outer, inner Iterator
	expand       func(Object) Object
}

func (c *flatMapCursor) Next() (Object, bool) {
	for c.outer != nil {
		if c.inner == nil {
			if failure := c.advance(); failure != nil {
				c.outer = nil
				return failure, true
			}
			continue
		}
		value, more := c.inner.Next()
		if !more {
			c.inner = nil
			continue
		}
		if value.Type() == ERROR_OBJ {
			c.outer = nil
		}
		return value, true
	}
	return nil, false
}

func (c *flatMapCursor) advance() *Error {
	v, ok := c.outer.Next()
	if !ok {
		c.outer = nil
		return nil
	}
	if err, ok := v.(*Error); ok {
		return err
	}
	result := c.expand(v)
	switch value := result.(type) {
	case *Error:
		return value
	case *IteratorPlan:
		if c.depth >= maxFlatMapDepth {
			return &Error{Kind: diagnostic.Runtime, Message: "flatMap nesting limit exceeded"}
		}
		c.inner = value.cursor(c.depth + 1)
		return nil
	default:
		return &Error{Kind: diagnostic.Runtime, Message: "flatMap callback must return Iterator"}
	}
}
