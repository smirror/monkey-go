# Unknown calls and symbolic tensor shapes

[SMT verification](verification.md) can prove that a call **cannot be
reached** without proving anything about the callee. It can also prove
properties of a dense sequence without enumerating every possible shape.
Neither extension changes execution or assumes that a call or shape is safe.

## Callbacks and external `dyn`

Save the following as `opaque.mk`. With Z3 on `PATH`, run
`./monkey verify --function guarded --prove opaque.mk`.

```monkey
interface Reader { read(self) -> i64 }
fn guarded(cb:fn(i64)->i64, r:dyn Reader, x:i64) -> Bool
    requires { x >= 0 }
{
    x >= 0 || cb(x) == r.read()
}
```

The precondition rules out the right operand. Without it, a negative `x`
reaches the callback and verification fails. The same rule applies to a
method on an external `dyn`, even if every implementation visible here
would be safe. A call contributes a false safety condition, like a
recursion cutoff. The result placeholder has no meaning on a safe path.
Ignoring the result, comparing repeated calls or putting the call in an
external precondition does not make it safe.

- Direct calls through local identifiers of monomorphic function type
  support eager arguments. The verifier still checks argument expressions,
  including supported `?` exits before the call. Indirect calls through
  other expressions and by-name callback calls remain unsupported.
- `Array`, `Matrix` and `Tensor` can `map` a function parameter or local
  alias when the receiver is provably empty. The receiver and callback
  expression must be safe. The result preserves every dimension and has
  empty data of the new element type. Shape `[]` has one element, not zero.
  Mapping a supported function literal over a known shape still expands
  its body for each element.
- An external `dyn` package, including one inside an aggregate, gets an
  arbitrary integer representing its **value equality class**, not an
  implementation index or object address. Copies preserve that token.
  Two inputs of the same contract can compare equal or unequal. No method
  or payload can be inferred from a token. A contract absent from the
  input layouts still uses the existing internal checked-witness model.
  Packing a concrete receiver into an open contract in the same query is a
  translation error: an external package might equal that pack. Giving
  them disjoint tags would incorrectly rule out that possibility.

A SAT result can identify a reachable cutoff or an abstract input, not
necessarily a failing concrete implementation. For example, an interface
may have no available implementation in this program. A translation
error means there is no query. Only UNSAT verifies; solver `unknown` and
timeouts also leave the property unproved.

## Operations without a fully known shape

```monkey
fn compatible(x:Tensor<i64>) {
    let z:Tensor<i64> = [0,0]
    x.mul(z).isOk() == (x.shape() == [2])
}
```

- For `add`, `sub`, `mul` and `div`, one statically known operand shape
  suffices. The verifier compares **all dimensions**, not just the volume.
  Both operands are evaluated. Unequal shapes return the runtime `Err`
  before scalar arithmetic. On equal shapes, the known operand determines
  the exact expansion, with the usual budget, operand order, overflow and
  division checks. A possible `Err` prevents treating `unwrapOr` as having
  the known operand's shape.
- `broadcastTo` accepts a literal target even if the source rank is unknown.
  Source axes align from the right. Missing leading dimensions act as ones;
  a singleton always reads coordinate zero. Rank and compatibility are
  checked even for empty targets. Invalid dimensions, incompatible shapes
  and the runtime size limit retain their `Err` payloads. The expansion
  budget also charges for indexing each target element along each axis.
- `transpose` accepts a literal permutation, including negative axes, or
  the no-argument matrix form. The rank must equal the permutation length;
  duplicate or out-of-range axes fail safety. The verifier permutes the
  dimensions and defines a fresh sequence of the original length. For
  each output index, it recovers the coordinates using the new strides
  and reads the input at the offset given by the original strides. This
  defines one value for each position without restricting the input.
  Empty and unsafe paths require no reads. The quantified formula can
  cause Z3 to return `unknown`, which is not a proof. For example, Z3
  5.5.0 verified `x.transpose().size()==x.size()` for `x:Matrix<i64>`
  but returned `unknown` for `x.transpose().size()==0`.
- On an unknown shape, `sliceAxis(0, start, stop)` supports symbolic bounds.
  Negative bounds count from the end and both endpoints are clipped. The
  selected rows form one interval of the logical row-major data. For a
  positive first dimension the row width is data length divided by that
  dimension. A zero first dimension gives empty data; trailing dimensions
  are preserved. Rank zero has no first axis and fails safety. The existing
  known-shape view expansion still uses literal axes and bounds.

These rules apply to arrays and matrices as well. They do not infer a
static shape from a precondition. Existing symbolic metadata, indexing,
reshape and rank conversions remain available.

## What would be needed for more coverage?

A signature does not guarantee termination, safety, determinism or the
absence of effects. Treating an unknown call as a total uninterpreted
function, or merely assigning a fresh return value, would hide failures.
One alternative is to restrict the entry point to a checked, exhaustive
set of callees and inline each body. Another is to specify permitted
failures and effects and check every provider against that contract.
Neither caller restriction nor provider evidence exists for open inputs.

Two unknown shapes give no static expansion count for a successful zip.
Nonleading slices need a separate mapping for each selected block.
Reductions and matrix products also require ordered intermediate safety
checks. These cases still need known shapes. Symbolic permutations and
nonliteral broadcast targets remain unsupported. An explicit bound
with a checked cutoff or a symbolic recurrence with a validity argument
could extend coverage. Silently truncating data or assuming a bound would
change the claim. Even supported queries involving recursive volume and
element validity can time out.

## Reproduction and counterexamples

```sh
MONKEY_REQUIRE_Z3=1 go test -count=1 ./src/verify \
  -run 'Test(Opaque|SymbolicTensor|RejectMixedDynamicLayouts|TensorExpansionGuards)'
```

The CLI prints raw solver model values, not replayed inputs. For example,
`fn f(x:Tensor<i64,0>){x.size()==0}` with `--prove` is false: the scalar
shape has volume one. On macOS arm64, Z3 5.5.0 returned SAT but printed
shape `[2]` instead of `[]` for this query. Running `z3 model_validate=true`
on the emitted SMT-LIB reported an invalid model. The same issue can
appear on a rank-zero slice. Check the shape and payload before replaying a
witness; this solver issue does not turn SAT into a successful verification.
