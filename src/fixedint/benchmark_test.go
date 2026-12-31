package fixedint

import (
	"math/big"
	"testing"
)

var valueSink Value
var bigSink *big.Int
var boolSink bool

type benchmarkCase struct {
	name string
	x, y Value
	bits int
	op   string
}

func BenchmarkChecked(b *testing.B) {
	cases := []benchmarkCase{
		{"u32_add", Value{lo: 123456}, Value{lo: 17}, 32, "add"},
		{"u64_mul", Value{lo: 1000000007}, Value{lo: 900000001}, 64, "mul"},
		{"u128_add", Value{hi: 0x123456789, lo: 0xffffffffffffffff}, Value{hi: 0x10, lo: 17}, 128, "add"},
		{"u128_mul", Value{hi: 1, lo: 1000000007}, Value{lo: 900000001}, 128, "mul"},
		{"u128_div64", Value{hi: 0xfedcba9876543210, lo: 0xfedcba9876543210}, Value{lo: 1000000007}, 128, "div"},
		{"u128_div128", Value{hi: 0xfedcba9876543210, lo: 0xfedcba9876543210}, Value{hi: 0x12345, lo: 0xabcdef0123456789}, 128, "div"},
	}
	for _, c := range cases {
		b.Run(c.name+"/bits", func(b *testing.B) { benchFixed(b, c) })
		b.Run(c.name+"/big", func(b *testing.B) { benchBig(b, c, false) })
		b.Run(c.name+"/big_reuse", func(b *testing.B) { benchBig(b, c, true) })
	}
}

func benchFixed(b *testing.B, c benchmarkCase) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var v Value
		var ok bool
		switch c.op {
		case "add":
			v, ok = c.x.Add(c.y)
		case "mul":
			v, ok = c.x.Mul(c.y)
		case "div":
			v, _, ok = c.x.QuoRem(c.y)
		}
		valueSink = v
		boolSink = ok && v.Fits(c.bits, false)
	}
}

func benchBig(b *testing.B, c benchmarkCase, reuse bool) {
	x, y := c.x.Big(), c.y.Big()
	v := new(big.Int)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !reuse {
			v = new(big.Int)
		}
		switch c.op {
		case "add":
			v.Add(x, y)
		case "mul":
			v.Mul(x, y)
		case "div":
			v.Quo(x, y)
		}
		bigSink = v
		boolSink = v.Sign() >= 0 && v.BitLen() <= c.bits
	}
}
