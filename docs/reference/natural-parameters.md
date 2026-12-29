# Natural parameters and checked shapes

In [checked Monkey](typed-execution.md), `const N` in a generic parameter
list declares a natural number, not a value of type `i64`. This opt-in
syntax works alongside ordinary type parameters. A natural argument is a
nonnegative integer literal that fits `i64`, or an enclosing natural
parameter. Zero is valid. No arithmetic, runtime variables or named value
constants are evaluated in these positions.

## Matrix multiplication

```monkey
struct Mat<const R, const C> { data: Matrix<i64> shape(R, C) }

fn product<const R, const K, const C>(a: Mat<R, K>, b: Mat<K, C>) -> Result<Mat<R, C>, String> {
    let values = a.data.matmul(b.data)?;
    ok(Mat<R, C> { data: values })
}

let a = Mat<2, 3> { data: [1, 2, 3; 4, 5, 6] };
let b = Mat<3, 4> { data: [1, 2, 3, 4; 5, 6, 7, 8; 9, 10, 11, 12] };
product(a, b) // Result<Mat<2,4>,String>
```

The first argument fixes `R = 2` and `K = 3`. The second must have three
rows and fixes `C = 4`. The successful result contains
`[38, 44, 50, 56; 83, 98, 113, 128]`. The wrapper preserves the
[ordinary `matmul` failure result](dense-tensor.md), for example on
integer overflow. `product<2, 3, 4>(a, b)` supplies the same arguments
explicitly.

With the same definitions, these fail at different stages:

- `product(a, Mat<2, 4> { data: Tensor.zeros<i64>([2, 4]) })` fails
  **before execution**: the two occurrences of `K` disagree.
- `Mat<2, 3> { data: a.data.transpose() }` fails **at construction**:
  the actual shape is `[3, 2]`, not `[2, 3]`. Equal element counts are
  not enough. Replacing a field also checks its shape before committing
  the update. Shape errors are runtime diagnostics, not `Err` values.
- `Mat { data: a.data }` without an expected type cannot infer `R` and
  `C`. The checker never reads dimensions from runtime data.

## Rank, axes and limits

```monkey
struct Vec<T, const N> { data: Array<T> shape(N) }
struct Batch<const B, const W> { data: Tensor<i64, 3> shape(B, 1, W) }
let empty: Vec<i64, 0> = Vec { data: [] };
let x = Batch<2, 65> { data: Tensor.zeros<i64>([2, 1, 65]) };
(empty.data.shape(), x.data.rank(), x.data.shape()) // ([0], 3, [2, 1, 65])
```

- In a struct with natural parameters, each direct Array, Matrix or
  Tensor field must have a fixed rank and a `shape(...)` clause with
  one literal or natural parameter per axis. Use `shape()` for rank zero.
  Repeated parameters require equal lengths. Empty axes still constrain
  every other length: `[0, 3]` differs from `[0, 4]`.
- `Tensor<T, 3>` still means rank three, not an axis of length three.
  The rank remains a literal from 0 to 64, not a natural variable.
  Axis lengths can exceed 64; existing allocation limits still apply.
  Projecting `x.data` returns an ordinary Tensor, not a new shaped type.
- Natural arguments participate in nominal struct and enum identity and
  [function specialization](explicit-generics.md). `Vec<i64, 2>` and
  `Vec<i64, 0x2>` are identical; `Vec<i64, 3>` is distinct. As with type
  parameters, a function's declared parameters must occur in its signature.
- Shape clauses describe direct struct fields only, not nested payloads,
  enum variants or arbitrary type expressions. Independent `type`
  declarations remain nongeneric. SMT verification does not model records
  with shape constraints.
