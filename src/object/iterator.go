package object

import (
	"fmt"
	"math"
)

// Iterator produces the next value in a sequence without allocating an array.
type Iterator interface {
	Next() (Object, bool)
}

// Iterable supplies a fresh cursor for each traversal of a value or lazy plan.
type Iterable interface {
	Iterator() Iterator
}

// Range represents [Start, Stop) for positive Step and (Stop, Start] for negative Step.
type Range struct {
	Start int64
	Stop  int64
	Step  int64
}

func (r *Range) Type() ObjectType { return RANGE_OBJ }
func (r *Range) Inspect() string {
	return fmt.Sprintf("range(%d, %d, %d)", r.Start, r.Stop, r.Step)
}

func (r *Range) Iterator() Iterator {
	return &rangeIterator{current: r.Start, stop: r.Stop, step: r.Step}
}

type rangeIterator struct {
	current int64
	stop    int64
	step    int64
	done    bool
}

func (it *rangeIterator) Next() (Object, bool) {
	if !it.inBounds() {
		return nil, false
	}
	value := it.current
	it.advance()
	return &Integer{Value: value}, true
}

func (it *rangeIterator) inBounds() bool {
	if it.done || it.step == 0 {
		return false
	}
	if it.step > 0 {
		return it.current < it.stop
	}
	return it.current > it.stop
}

// Avoid wrapping int64 at either boundary when calculating the next element.
func (it *rangeIterator) advance() {
	if it.step > 0 && it.current > math.MaxInt64-it.step {
		it.done = true
		return
	}
	if it.step < 0 && it.current < math.MinInt64-it.step {
		it.done = true
		return
	}
	it.current += it.step
}

func (a *Array) Iterator() Iterator {
	return &arrayIterator{array: *a}
}

type arrayIterator struct {
	array Array
	index int
}

func (it *arrayIterator) Next() (Object, bool) {
	value, ok := it.array.At(int64(it.index))
	if !ok {
		return nil, false
	}
	it.index++
	return value, true
}

// IteratorCapacity is a reservation hint for a built-in cursor. A
// transform may drop elements or stop early, so do not size from its source.
func IteratorCapacity(iter Iterator) int {
	// At most 1 MiB of interface slots on 64-bit hosts, even for huge ranges.
	var limit uint64 = 1 << 16
	for {
		switch it := iter.(type) {
		case *takeCursor:
			if it.remaining <= 0 {
				return 0
			}
			limit = min(limit, uint64(it.remaining))
			iter = it.input
		case *arrayIterator:
			return int(min(limit, uint64(it.array.Len()-it.index)))
		case *rangeIterator:
			if !it.inBounds() {
				return 0
			}
			d, step := uint64(it.stop)-uint64(it.current), uint64(it.step)
			if it.step < 0 {
				d, step = -d, -step
			}
			// The unsigned distance also covers ranges crossing both signed extremes.
			return int(min(limit, (d-1)/step+1))
		default:
			return 0
		}
	}
}
