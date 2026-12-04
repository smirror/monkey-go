# Explicit shared references (#262)

```monkey
let cell: Ref[i64] = ref(1);
let alias = cell;
write_ref(alias, 42);
read_ref(cell); // 42
let slots = [cell];
let change = fn(r: Ref[i64]) -> Unit { write_ref(r, 7) };
change(cell);
```

Ref[T] is an explicitly shared mutable cell. A normal assignment copies
the reference, not its payload. An immutable binding may still reference
a mutable cell; let mut controls rebinding the variable separately.
The operations ref(value), read_ref(cell), and write_ref(cell, value)
are eager, evaluate arguments once in source order, and do not replace
get(collection,index). write_ref returns Unit. Nil and legacy Null are
not valid payloads.

The static payload type is invariant: Ref[i64] cannot be converted to
Ref[i64 | String]. An explicit contextual Ref annotation may widen the
initial value when creating a fresh cell. Writes must be assignable to
that cell's declared payload; exact literal fitting uses the ordinary
rules. In unchecked mode the cell is dynamically typed.

Reference equality compares cell identity, not the current payload.
Structural containers compare embedded references by the same identity
rule. References cannot be hash keys. Inspect is opaque (Ref(<shared>))
and does not follow the payload, so displaying or comparing reference
cycles terminates. Dynamic code and host values may create cycles; closed
static types cannot yet express general recursive Ref layouts. Go GC
reclaims unreachable cycles. Thread safety, borrowing, explicit lifetimes
and automatic dereference are not introduced.

Ordinary value operations remain non-destructive. The reference is the
explicit boundary where updates may be observed through aliases. Nested
array/map/record path updates are a separate issue (#261); there is no
implicit update through a Ref. Compiler and VM are unchanged.
