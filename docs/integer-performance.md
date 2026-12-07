# Fixed integer arithmetic performance

All non-default integer widths use the same checked, immutable
two-limb value kernel. The legacy default i64 remains native int64.
The interpreter still allocates boxed result objects; these measurements
isolate the arithmetic and width check rather than the whole interpreter.

Local prototype: Go 1.23.2, linux/amd64, AMD EPYC 9V74,
100 ms per benchmark, three runs; median ns/op.
Big.Int baseline creates a fresh result per operation (immutable result
semantics); inputs are reused. The two-word result is a value.
The benchmark does not measure parsing, dynamic dispatch, or boxing.

| Operation | math/bits | math/big.Int (fresh result) |
| --- | ---: | ---: |
| u32 addition | 3.17 | 64.93 |
| u64 multiplication | 4.84 | 64.90 |
| u128 addition | 2.95 | 63.19 |
| u128 multiplication | 4.52 | 70.68 |
| u128 / u64 | 6.82 | 86.93 |
| u128 / u128 | 11.59 | 153.30 |

Prototype kernel allocations: zero; big.Int baseline: 2–3 allocations
per operation. Performance depends on the compiler, hardware, operand
distribution, and whether big.Int storage can be reused. These are local
microbenchmarks, not a claim that all Monkey programs improve by the
same factor. Reproduce with:

```sh
go test ./src/fixedint -bench BenchmarkChecked -benchmem -count=3
```

Correctness is tested against math/big for signed random inputs,
carry/borrow and multiplication overflow, single- and double-limb
division and remainder, and exact binary64 comparisons. The language
suite separately checks all declared integer widths, constants, hash
identity, value semantics, and existing i64/f64 compatibility.
