package arraystore

import (
	"math"
	"math/rand"
	"slices"
	"testing"
)

func TestChunkedSharesOnlyUntouchedBlocks(t *testing.T) {
	values := make([]int64, BlockSize*3-1)
	for i := range values {
		values[i] = int64(i)
	}
	a := NewChunked(values)
	values[0] = -9
	if first, _ := a.At(0); first != 0 {
		t.Fatal("constructor retained host slice")
	}
	b, ok := a.With(BlockSize, 42)
	if !ok {
		t.Fatal("update failed")
	}
	if &a.blocks[0][0] != &b.blocks[0][0] || &a.blocks[2][0] != &b.blocks[2][0] ||
		&a.blocks[1][0] == &b.blocks[1][0] {
		t.Fatal("incorrect update sharing")
	}
	if v, _ := a.At(BlockSize); v != BlockSize {
		t.Fatal("original changed")
	}
	pushed := a.Push(99)
	if &pushed.blocks[0][0] != &a.blocks[0][0] || &pushed.blocks[2][0] == &a.blocks[2][0] {
		t.Fatal("append copied full blocks or shared a mutable tail")
	}
	if pushed.Len() != a.Len()+1 {
		t.Fatal("incorrect length")
	}
	next := pushed.Push(100)
	if &next.blocks[2][0] != &pushed.blocks[2][0] {
		t.Fatal("full tail was not shared")
	}
	copy := next.Copy()
	copy[0] = -1
	if v, _ := next.At(0); v != 0 {
		t.Fatal("host copy changed stored data")
	}
}

func TestStorageAgainstSliceSnapshots(t *testing.T) {
	rng := rand.New(rand.NewSource(20261208))
	type snapshot struct {
		flat    Flat[int64]
		chunked Chunked[int64]
		want    []int64
	}
	all := []snapshot{{}}
	for step := 0; step < 3000; step++ {
		prior := all[rng.Intn(len(all))]
		next := prior
		next.want = slices.Clone(prior.want)
		value := rng.Int63()
		if len(prior.want) == 0 || rng.Intn(3) == 0 {
			next.flat = prior.flat.Push(value)
			next.chunked = prior.chunked.Push(value)
			next.want = append(next.want, value)
		} else {
			position := rng.Intn(len(prior.want))
			index := int64(position)
			if rng.Intn(2) == 0 {
				index -= int64(len(prior.want))
			}
			var ok bool
			next.flat, ok = prior.flat.With(index, value)
			if !ok {
				t.Fatal("flat update failed")
			}
			next.chunked, ok = prior.chunked.With(index, value)
			if !ok {
				t.Fatal("chunked update failed")
			}
			next.want[position] = value
		}
		all = append(all, next)
	}
	// Force several directory/block boundaries independently of branch
	// depth in the randomized persistence test.
	a, b := NewFlat([]int64{}), NewChunked([]int64{})
	var want []int64
	for i := 0; i < 4097; i++ {
		a = a.Push(int64(i))
		b = b.Push(int64(i))
		want = append(want, int64(i))
		if i%BlockSize == 0 {
			all = append(all, snapshot{a, b, slices.Clone(want)})
		}
	}
	for _, s := range all {
		if !slices.Equal(s.flat.Copy(), s.want) || !slices.Equal(s.chunked.Copy(), s.want) {
			t.Fatal("persistent snapshot mismatch")
		}
		if s.flat.Len() != len(s.want) || s.chunked.Len() != len(s.want) {
			t.Fatal("length mismatch")
		}
		for _, index := range []int64{math.MinInt64, math.MaxInt64, -int64(len(s.want)) - 1, int64(len(s.want))} {
			if _, ok := s.flat.At(index); ok {
				t.Fatal("invalid flat index")
			}
			if _, ok := s.chunked.At(index); ok {
				t.Fatal("invalid chunked index")
			}
			if _, ok := s.flat.With(index, 1); ok {
				t.Fatal("invalid flat write")
			}
			if _, ok := s.chunked.With(index, 1); ok {
				t.Fatal("invalid chunked write")
			}
		}
	}
}
