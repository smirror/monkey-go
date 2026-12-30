package engine

import (
	"fmt"
	"math/big"
	"monkey-go/src/object"
	"testing"
)

func TestAllIntegerWidthsRuntimeBoundaries(t *testing.T) {
	for _, width := range []int{8, 16, 32, 64, 128} {
		for _, signed := range []bool{true, false} {
			prefix := "u"
			if signed {
				prefix = "i"
			}
			name := fmt.Sprintf("%s%d", prefix, width)
			t.Run(name, func(t *testing.T) {
				s := NewSession(Options{Typed: true})
				min := new(big.Int)
				max := new(big.Int).Lsh(big.NewInt(1), uint(width))
				if signed {
					max.Rsh(max, 1)
					min.Neg(max)
				}
				max.Sub(max, big.NewInt(1))
				executeTypedWant(t, s, "let lo:"+name+"="+min.String()+"; lo", min.String())
				executeTypedWant(t, s, "let hi:"+name+"="+max.String()+"; hi", max.String())
				executeTypedWant(t, s, "hi-1", new(big.Int).Sub(max, big.NewInt(1)).String())
				executeTypedWant(t, s, "lo+1", new(big.Int).Add(min, big.NewInt(1)).String())
				typedFailureWant(t, s, "hi+1", "integer overflow")
				typedFailureWant(t, s, "lo-1", "integer overflow")
				typedFailureWant(t, s, "hi*2", "integer overflow")
				typedFailureWant(t, s, "hi/0", "division by zero")
				typedFailureWant(t, s, "hi%0", "modulo by zero")
				if signed {
					typedFailureWant(t, s, "-lo", "integer overflow")
					typedFailureWant(t, s, "lo/(-1)", "integer overflow")
					executeTypedWant(t, s, "lo%(-1)", "0")
				}
				executeTypedWant(t, s, "hi", max.String())
				executeTypedWant(t, s, "lo", min.String())
			})
		}
	}
}

func TestWideIntegerExactOperationsAndConversions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	for _, tc := range []struct{ source, want string }{
		{"let n:u128=18446744073709551616; n*(n/2)", "170141183460469231731687303715884105728"},
		{"let wide:u128=340282366920938463463374607431768211455; type(wide)", "U128"},
		{"wide/2", "170141183460469231731687303715884105727"},
		{"wide%2", "1"},
		{"wide==340282366920938463463374607431768211455", "true"},
		{"wide<340282366920938463463374607431768211456.0", "true"},
		{"wide==340282366920938463463374607431768211456.0", "false"},
		{"let m:i128=-170141183460469231731687303715884105728; m== -170141183460469231731687303715884105728.0", "true"},
		{"let negative:i128=-18446744073709551617; negative/2", "-9223372036854775808"},
		{"negative%2", "-1"},
		{"let word:u64=18446744073709551615; type(word)", "U64"},
		{"word==18446744073709551615", "true"},
		{"18446744073709551616.0>word", "true"},
		{"u64(wide/18446744073709551617)", "18446744073709551615"},
		{"u128(\"340282366920938463463374607431768211455\")", "340282366920938463463374607431768211455"},
		{"i128(\"-170141183460469231731687303715884105728\")", "-170141183460469231731687303715884105728"},
		{"u128(18446744073709551616.0)", "18446744073709551616"},
		{"u64(18446744073709549568.0)", "18446744073709549568"},
		{"u128(-0.9)", "0"},
		{"string(wide)", "340282366920938463463374607431768211455"},
		{"float(word)==18446744073709551616.0", "true"},
		{"f32(word)==18446744073709551616.0", "true"},
		{"int(i128(-9223372036854775808))", "-9223372036854775808"},
		{"string(340282366920938463463374607431768211455)", "340282366920938463463374607431768211455"},
		{"type(u16(65535))", "U16"},
		{"type(i16(-32768))", "I16"},
		{"type(i8(-128))", "I8"},
	} {
		executeTypedWant(t, s, tc.source, tc.want)
	}
	for _, tc := range []struct{ source, want string }{
		{"wide+1", "integer overflow"},
		{"int(word)", "integer conversion overflow"},
		{"int(wide)", "integer conversion overflow"},
		{"u64(wide)", "integer conversion overflow"},
		{"i128(wide)", "integer conversion overflow"},
		{"u128(\"340282366920938463463374607431768211456\")", "integer conversion overflow"},
		{"i128(\"-170141183460469231731687303715884105729\")", "integer conversion overflow"},
		{"u64(18446744073709551616.0)", "integer conversion overflow"},
		{"f32(wide)", "non-finite float value"},
		{"u128(\"1.5\")", "invalid integer string"},
	} {
		typedFailureWant(t, s, tc.source, tc.want)
	}
}

func TestWideConstantsAndContainers(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "const max:u128=340282366920938463463374607431768211455; const half=max/2; type(half)", "U128")
	executeTypedWant(t, s, "half", "170141183460469231731687303715884105727")
	executeTypedWant(t, s, "const min:i128=-170141183460469231731687303715884105728; min", "-170141183460469231731687303715884105728")
	executeTypedWant(t, s, "let mut a:Array<u128>=[max,1]; a[1]+=1; a", "[340282366920938463463374607431768211455, 2]")
	typedFailureWant(t, s, "a[0]+=1", "integer overflow")
	executeTypedWant(t, s, "a", "[340282366920938463463374607431768211455, 2]")
	executeTypedWant(t, s, "let mut h:HashMap<u128,i64>={1:10,18446744073709551617:20,340282366920938463463374607431768211455:30}; h[18446744073709551617]+=22; (h.get(1),h.get(18446744073709551617),h.get(max))", "(Some(10), Some(42), Some(30))")
	executeTypedWant(t, s, "let w:u64=18446744073709551615; let q:u128=18446744073709551615; {w:42}=={q:42}", "true")
	executeTypedWant(t, s, "[max,w,1,0.5].sort()", "[0.5, 1, 18446744073709551615, 340282366920938463463374607431768211455]")
	executeTypedWant(t, s, "match max{340282366920938463463374607431768211455=>42,_=>0}", "42")
	executeTypedWant(t, s, "match min{-170141183460469231731687303715884105728=>42,_=>0}", "42")
	executeTypedWant(t, s, "struct P{x:u128}; method P.next(mut self)->P{self.x+=1;self}; P{x:18446744073709551616}.next().x", "18446744073709551617")
	executeTypedWant(t, s, "let id=fn<T>(x:T)->T{x}; id<u128>(340282366920938463463374607431768211455)", "340282366920938463463374607431768211455")
	result := executeTypedWant(t, s, "max", "340282366920938463463374607431768211455")
	result.Value.(*object.FixedInteger).BigValue().SetInt64(0)
	executeTypedWant(t, s, "max", "340282366920938463463374607431768211455")
	typedFailureWant(t, s, "const overflow=max+1", "constant evaluation: integer overflow")
}
