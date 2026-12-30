# Collection verification inventory

[Intrinsic methods](intrinsic-methods.md) describes the receivers. The
[case table](../../scripts/collection_claims.tsv) gives the exact assertion for
each row below. It includes the [standard library's array examples](standard-library.md),
[coordinate and rank rules](dense-tensor.md), tagged values, formatting and
iterator terminals. These are method calls, not similarly named compatibility
functions from user modules. Indexing, slicing, `Iterator.unfold` and rank-zero
lookup are included even though they are not ordinary method names.

## Replay

Use Python 3, Go and Z3 on PATH. From the checkout to measure, run the
script **by path** from the checkout containing this inventory:

```sh
python3 /path/to/inventory/scripts/verify_collections.py --observe
python3 /path/to/inventory/scripts/verify_collections.py --prefix Array.sort
python3 /path/to/inventory/scripts/verify_collections.py
```

Use the first command for a partial stack, the second on the sort branch,
and the last for the combined tree. No installation or checkout is performed.
The runner checks all 62 method names in `src/methods/methods.go` for missing
examples, builds the CLI in temporary storage and emits JSON for each case.
Each proposition and its negation must run as true and false respectively on
both `--types` and `--engine=vm`. For the same source without the outer print,
`verify --function f --prove` must report `verified` then `failed`, not just
a nonzero exit. Missing solvers, type errors, unsupported queries, timeouts
and unknown answers cannot substitute for a proof or counterexample.
`--observe` records failures without enforcing the final count.

## Measured attribution

The 140 pairs below were replayed on **each** of nine independent revisions
with Z3 5.5.0. This is a comparison against main `664cfcb`, not a statement
that sibling PRs are included in this inventory branch. The middle column is
cumulative only along a given branch. It excludes the seven Stream refusals.
The right column identifies the additional passing pairs over the parent.

| Revision | Proof + counterexample pairs | Coverage gained |
| --- | ---: | --- |
| main `664cfcb` | 78 | Existing rows listed below |
| #632 `7c21bcac` | 94 | Array.reverse, Array.slice, Matrix.slice, HashMap.bool and the 12 non-format String rows |
| #636 `ef1a9806` | 99 | HashMap.len, keys, values, entries and integer order |
| #640 `43de1c60` | 95 | Array.toMatrix |
| #641 `47cf6067` | 97 | Array.sort, sort.comparator and sort.text |
| #642 `2ea6759d` | 101 | Option and Result map, andThen, orElse; Result.mapErr |
| #643 `3e33400a` | 108 | All 14 Iterator rows |
| #644 `5b5cb1d4` | 98 | String, Integer, Float and Bool format |
| #645 `e8c39659` | 99 | Array.map.int, map.float, map.string, filter and filter.text |

### Receiver-by-receiver results

Unless listed as a gain above, the following proof pairs already passed on
main. Each listed case is a witness, not a proof for every possible callback,
shape or input. For example, the original numeric `Array.map` was supported;
that did **not** imply support for `map(int)` or `filter`.

- **Array**: len, first, last, rest, push, get, index, slice, map (including
  int, float and string conversions), filter (numeric and text), reverse,
  default numeric and byte-string sort, comparator sort and toMatrix.
  Sorting is stable. Custom orders on symbolic lengths are more restricted
  than explicit merge schedules on known sizes. Arbitrary callback values
  and effectful callbacks are not assumed pure.
- **Array, Matrix and Tensor**: shape, rank, size, separate and array get
  coordinates, map, flatten, reshape, explicit transpose, sliceAxis,
  broadcastTo, sum, min, max, matmul, add, sub, mul and div. Matrix also
  has no-argument transpose, toArray and rectangular slicing. These cases
  use concrete shapes; they do not certify every dynamic shape or overflow.
- **Tuple**: get, index and len. **HashMap**: get, index, contains, remove,
  merge, len, keys, values and entries. Check Bool, numeric and text order,
  including last-write wins. The projection fixtures construct maps;
  #639 covers symbolic finite inputs separately, not by sampling keys.
- **String**: len, get, index, slice, split, replace, trim, upper, lower,
  startsWith, endsWith, contains and format. Numeric padding, a floating
  literal and Bool formatting have separate rows. Arbitrary symbolic float
  formatting is not supported. Concrete Unicode checks are not universal
  results about repeated case mapping.
- **Option / Result**: isSome, isOk, errorValue, both unwrapOr cases and
  the seven callback combinations above. Unselected callbacks must not run.
- **Iterator**: iter on Array, Range and String; collect, take, map, filter,
  enumerate, zip, flatMap, fold, any, all, find and unfold. The verifier must
  show exhaustion or a terminal that has already stopped demanding values.
  Reaching the expansion bound with work outstanding is not success.
- **Stream**: next, map, filter, take, collect, close and use. Both engines
  consume controlled stdin. Both solver requests must specifically reject
  the Stream type, even on main. These are **seven rejection tests, not
  proofs**. A live handle has externally supplied data, read errors, cursor
  state and close effects. Replacing it with a pure iterator changes the
  program. Verify pure processing after materialization, not host delivery
  or cleanup. See the [stream boundary](../design/stream-boundary.md).

Recursive storage is checked separately: #638 introduces recursive collection
layouts and #646 compares heterogeneous Union payloads extensionally. In
particular, a recursive list and ordinary sequence are not compared by SMT
sort identity or by looking at a finite prefix. Run `go test -count=1 ./src/verify`
with `MONKEY_REQUIRE_Z3=1` on that branch for positive and negative claims.
