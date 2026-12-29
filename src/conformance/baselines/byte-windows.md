# Reading small fields from binary frames (#605)

**Keep ordinary `Array<u8>` slices. Do not add a public View.** For a field that
escapes, copy the four slots or keep the decoded number. On both engines,
retaining the prototype instead pinned about 4 MiB per 256 KiB file. Even
when nothing escaped, the window created more allocation traffic than a
slice plus `std:bytes.readU32BE` at every size tested. Avoiding the slot
copy did not pay for the record, bounds checks, options and calls here.

For a hot loop, first try a checked offset into the existing value. At
256 KiB, `offset` vs `sliceAt` saved 2,048 allocations and 65,537 B per
parse in the interpreter, 2,564 allocations and 90,876 B in the VM. This
comparison uses the same decoder; the interpreter timing ranges overlap.
An offset-taking library decoder is worth investigating before changing
storage or adding a type. No API, VM, ownership or storage policy changes
are needed for this experiment.

## What the prototype means

The [test-only Monkey program](../testdata/byte_window.mk) stores the
snapshot itself and an absolute start and size. `whole` takes an owned
array. `part` takes a relative start and count, checks against the parent
before adding offsets, and returns `None` on negative or excessive ranges.
Nested windows point directly to the original base. A valid empty window,
including at the end, drops the base. `word` accepts exactly four bytes;
`owned` returns an ordinary value slice. Unlike `part`, existing slices
clip signed half-open bounds, so a truncated slice still needs the decoder's
exact-width check. No borrowed pointer, public Ref or shared mutation.

[Tests](../byte_window_test.go) run checked source in the interpreter and
VM, including nested snapshots across indexed writes, updates of a converted
copy, empty and overflowing bounds, immutable writes, invalid axes,
truncated headers and excessive payload lengths. `std:bytes.u32BE` and
both endian readers check the owned representation. Encoding is not in
the timed loop: all readers start with identical pre-encoded bytes.

This is a record, **not** an opaque or validated foreign handle. Only use
its constructors; code can otherwise forge fields or inspect the whole
base. The file test returns a window from a function, clears the exported
owned array's boxed slots in Go, replaces the file, closes the root, forces
GC and reads the original field in a later submission. `std:fs.readBytes`
[builds its own array](../../builtin/standard_bytes.go) of immutable u8
values; no file descriptor or temporary read buffer backs the result.
Keep raw Go `Elements` private to the runtime or export a copy, not a
window's base. A REPL binding to the input can itself keep it alive.
The [C embedding](../../embedding/README.md#session-and-calls) copies
borrowed text during a call and exposes i64 calls, not byte windows.
Do not retain foreign pointers or lend Go storage to native code. No
native buffer interface or native lifetime test is implied here.

## Reproduce

Measured at `23b167aea0691505918bcfe9649b7f1381801ad2` (base `664cfcb`).
The subsequent benchmark harness refactor preserves the workloads and timing
boundaries. Apple M4 Pro, macOS 27.3.1 arm64, Go 1.27.5. From the repo root:

```sh
export GOMAXPROCS=3 GOGC=100 GOMEMLIMIT=off
go test -count=1 ./src/conformance -run '^TestByteWindow'
for spec in Parse:128x Keep:1x Storage:150ms; do
  go test ./src/conformance -run '^$' -bench "^BenchmarkByteWindow${spec%:*}$" \
    -benchmem -cpu=3 -count=5 -benchtime="${spec#*:}"
done
```

Each cell is the median of five runs (min–max where different after
rounding; retained bytes rounded to integers). Other jobs were active.
These are sequential samples, not randomized pairs or significance tests.
Recheck small differences on an idle host. B/op is cumulative allocation,
not retained heap or RSS.

## Parsing

One operation is one warm checked `parse()` submission, including frontend,
VM append where applicable, execution and result check. Every 16 submissions
start a new session outside timing, read the file once, prepare **all**
representations (including runtime-rank Tensor widening), initialize modules
and check one untimed parse. This bounds VM program growth but does not
exclude GC of setup objects. Compare readers within an engine, not pure
instruction costs. The [benchmarks](../byte_window_benchmark_test.go) use:

- 256 B: 8 frames averaging 32 B; 8 KiB: 256 averaging 32 B;
  256 KiB: 256 averaging 1,024 B. The last two hold header count fixed.
- Two big-endian u32 fields per frame: payload length and ID. Payloads
  alternate one byte below/above their mean, giving unaligned headers.
  The parser checks remaining length, skips payloads and sums IDs in i64.
  Go encodes the inputs and computes the expected sum from the original
  IDs. This measures repeated small reads, not payload throughput.
- `slice`: `[p:p+4]` then the standard reader. `tensor`: `sliceAxis` on
  `Tensor<u8>` then `flatten` and the same reader. `sliceAt`: the array
  slice with a local offset decoder at zero. `view`: `part` then `word`
  calling that decoder on the base. `offset`: the decoder directly at `p`.
  The local decoder uses the standard reader's arithmetic, not its call
  structure. Do not attribute the full `slice`–`offset` gap to copying.

| Bytes | Engine | Reader | ns/op | B/op | allocs/op |
| ---: | --- | --- | ---: | ---: | ---: |
| 256 | interp | slice | 67645 (65239–72394) | 79746 (79738–79759) | 1446 |
| 256 | interp | tensor | 76708 (75492–79402) | 84490 (84488–84494) | 1590 |
| 256 | interp | sliceAt | 61953 (59652–62899) | 75263 (75257–75265) | 1366 |
| 256 | interp | view | 91607 (90781–97366) | 90897 (90894–90907) | 1622 |
| 256 | interp | offset | 58587 (58265–61059) | 73209 (73209–73216) | 1302 |
| 256 | vm | slice | 132954 (128984–135192) | 133651 (133648–133655) | 1313 |
| 256 | vm | tensor | 137181 (135629–144052) | 137789 (137773–137792) | 1443 |
| 256 | vm | sliceAt | 131097 (126599–132494) | 130100 (130097–130103) | 1297 |
| 256 | vm | view | 143248 (140359–144990) | 134251 (134248–134255) | 1375 |
| 256 | vm | offset | 126035 (125507–126948) | 126514 (126512–126518) | 1213 |
| 8192 | interp | slice | 1746510 (1695003–1820570) | 1286282 (1286267–1286316) | 34183 |
| 8192 | interp | tensor | 1900788 (1882279–1913292) | 1437853 (1437852–1437867) | 38791 |
| 8192 | interp | sliceAt | 1535605 (1491555–1571612) | 1142885 (1142878–1142894) | 31623 |
| 8192 | interp | view | 2243270 (2228510–2471306) | 1642696 (1642686–1642721) | 39815 (39815–39816) |
| 8192 | interp | offset | 1506642 (1472376–1545514) | 1077324 (1077323–1077337) | 29575 |
| 8192 | vm | slice | 1118621 (1113473–1124495) | 854034 (854026–854044) | 23386 |
| 8192 | vm | tensor | 1255459 (1234455–1328205) | 981189 (981175–981198) | 27484 |
| 8192 | vm | sliceAt | 1099929 (1092029–1123472) | 751244 (751235–751249) | 22874 |
| 8192 | vm | view | 1510674 (1465961–1553233) | 890350 (890334–890357) | 25432 |
| 8192 | vm | offset | 1033749 (1027588–1046141) | 660341 (660339–660356) | 20310 (20309–20310) |
| 262144 | interp | slice | 1785971 (1759044–1797307) | 1286103 (1286099–1286117) | 34182 |
| 262144 | interp | tensor | 1915567 (1901359–2039930) | 1437678 (1437673–1437682) | 38790 |
| 262144 | interp | sliceAt | 1540492 (1509948–1566001) | 1142733 (1142732–1142736) | 31622 |
| 262144 | interp | view | 2269596 (2241610–2305028) | 1642475 (1642468–1642485) | 39814 |
| 262144 | interp | offset | 1486747 (1470639–1555437) | 1077196 (1077189–1077199) | 29574 |
| 262144 | vm | slice | 1123363 (1117165–1130428) | 853867 (853866–853869) | 23385 |
| 262144 | vm | tensor | 1283024 (1265362–1312927) | 981025 (981020–981029) | 27483 |
| 262144 | vm | sliceAt | 1085389 (1077892–1092380) | 751097 (751093–751103) | 22873 |
| 262144 | vm | view | 1528280 (1478894–1616724) | 890178 (890171–890182) | 25431 |
| 262144 | vm | offset | 1052164 (1051026–1072004) | 660221 (660213–660222) | 20309 |

## Retained heap

Bytes per surviving ID, measured separately from parsing. `Keep` returns
only a collection of results, each from a fresh file read. Retain the first
ID as a four-byte slice, flattened Tensor slice, window, window converted
back to an array (`owned`), or decoded `Option<u32>` (`offset`). `sliceAt`
would retain the same slice as `slice`. Four batches of 128 IDs (8 per
batch at 256 KiB) survive a forced GC. The [live heap helper](../retained_views_benchmark_test.go)
compares `HeapAlloc` after GC before and after, with `KeepAlive` for the
roots. Divide the signed delta by the number of IDs. Sessions and temporary
objects are not roots. Ignore `Keep`'s batch setup timings.

The retained base is an array of interface slots, not raw bytes: about
16 B per input byte here, plus allocator rounding and metadata. A small
copy retains just its slots and shared immutable scalars. Collection slots,
layout overhead and runtime noise are included; in particular the smaller
sample of large files cannot resolve differences of a few dozen bytes.
Several windows on **one** base could amortize its cost; this measures one
survivor per independent base, not that case or peak memory.

| Bytes | Engine | slice | tensor | view | owned | offset |
| ---: | --- | ---: | ---: | ---: | ---: | ---: |
| 256 | interp | 128 (127–131) | 127 (127–128) | 5049 (5049–5050) | 128 (127–128) | 72 (71–72) |
| 256 | vm | 128 | 128 (127–128) | 5049 | 128 | 72 (71–72) |
| 8192 | interp | 128 | 128 | 131257 | 128 (128–129) | 72 (72–73) |
| 8192 | vm | 128 | 128 (128–129) | 131257 | 128 (128–129) | 72 (72–73) |
| 262144 | interp | 95 (94–96) | 94 (94–98) | 4194591 (4194590–4194598) | 94 (94–96) | 39 (38–40) |
| 262144 | vm | 97 (94–98) | 98 (94–103) | 4194592 (4194591–4194598) | 98 (94–98) | 38 (38–42) |

## Storage control

Separate Go microbenchmark, **not** an engine speedup. File input uses
boxed slots even when experimental array literals are enabled. Instead,
construct the same 256 KiB u8 input with `NewArrayWithStorage` outside
timing. Time just `Array.Slice` starting at byte 4. Measure live bytes
separately for eight independent surviving slices. Scalar fixtures are
shared, not their base arrays. Compare four bytes with three quarters of
the base; neither timing includes decoding or initial packing.

[Boxed arrays](../../object/array_slice.go) clone slots. Internal chunked
and packed storage can share at least half the original base, but compact
small ranges (including reboxing/repacking costs for packed u8). Likewise
[dense selections](../../object/dense_views.go) compact small ranges and
can share wide ones. Wide sharing reduced allocation traffic dramatically,
not necessarily retained heap: the wide chunked slice kept more live than
the boxed copy. No evidence here for relaxing the small-range rule. This
does not rule out a specialized native decoder or an unboxed view, and
does not cover wide payload processing, streaming or repeated updates.

| Storage | Length | ns/op | B/op | allocs/op | retained-B/root |
| --- | ---: | ---: | ---: | ---: | ---: |
| boxed | 4 | 37.87 (32.57–39.48) | 112 | 2 | 118 |
| boxed | 196608 | 535940 (531825–626105) | 3145776 | 2 | 3145782 (3145782–3145784) |
| chunked | 4 | 90.86 (86.18–141.10) | 272 | 4 | 214 (214–228) |
| chunked | 196608 | 25.01 (24.56–26.90) | 80 | 2 | 4833462 (4833462–4833464) |
| packed | 4 | 159.80 (146.20–164.00) | 392 | 7 | 208 (206–208) |
| packed | 196608 | 23.24 (22.96–23.59) | 80 | 2 | 377062 |
