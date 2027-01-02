# Checking intrinsic `map` and `filter` registrations (#667)

`methods.Transforms()` defines the intrinsic names, receiver kinds, arity
(two operands: receiver and callback), and Evaluator/VM support. The checker
uses it for argument counts and receiver eligibility; the compiler uses the
VM receiver lists. Bytecode keeps its existing operand indices. Both engines
use the shared names but retain their own callback adapters. Inference and
user method resolution are unchanged.

| Method | Receivers in both engines |
| --- | --- |
| `map` | Array, Matrix, Tensor, Iterator, Stream, Option, None, Result |
| `filter` | Array, Iterator, Stream |

Run from the repository root:

```sh
GOMAXPROCS=2 go test -p 2 -count=1 -v ./src/conformance ./src/vm -run '^TestTransform'
```

`TestTransformConsumers` checks the name and arity in
`bytecode.CollectionMemberOperand` **before** compiling each of the 11 pairs.
`TestTransformMissingRegistration` omits `filter` at this lookup and observes
`bytecode: missing Iterator.filter with arity 2` without compiling or changing
production tables. Separately, the tests check the selected intrinsic and
receiver kind and decode the actual collection instruction.

- **Checked source:** both engines agreed on 11 successful calls and 33 static
  rejections (missing, extra or non-function argument). These diagnostics
  precede callback dispatch. Nullary user methods of both names still work.
- **Runtime adapters:** `TestTransformRuntimeCallbacks` constructs a receiver
  with checked source, then bypasses checking for the invalid call. It passes
  an integer instead of a callback through dynamic `evaluator.Eval` and the
  VM's `collectionResult`. All ten active pairs reject a non-callable. The
  Evaluator reports `callback must be a function, got INTEGER` (runtime);
  the VM reports `callback must be a function` (bytecode). Inactive `None`
  and `Err` maps return the original receiver without resolving the callback.

## Verifier limits

These tests build queries, not solver proofs. All nine non-stream examples
build with `verify.Build`. Both Stream examples reject ordinary verification
and build only with `BuildWithStream` and an explicit bounded input contract.
This is not support for arbitrary callbacks or inputs:

- Array callbacks cannot capture mutable cells. Iterator traversal needs a
  local plan within the expansion limit and a literal callback without cell captures.
- Matrix/Tensor literal mapping needs an encodable shape within the tensor
  budget; arbitrary named callbacks are not modeled as literal bodies.
- Option/None/Result callbacks must be literals or checked immutable top-level
  functions. Stream callbacks must be inline with one eager immutable parameter.
