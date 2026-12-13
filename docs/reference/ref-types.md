# Explicit shared references

> **Planned language change ([#464](https://github.com/smirror/monkey-go/issues/464)).**
> This page documents the currently implemented public Ref feature, not the
> intended long-term API. Ref is scheduled for removal from source-visible
> types, factories and operations. Internal binding/capture cells, host
> memory management and immutable storage sharing will remain.

## Migration target (not implemented yet)

Use ordinary mutable bindings and value replacement for data updates.
A stateful closure can deliberately retain a private mutable binding:

```text
fn counter() {
    let mut n = 0
    fn() { n += 1; n }
}
let next = counter()
next() // 1
next() // 2
```

The change deliberately removes arbitrary shared mutable cells embedded in
data values. Graphs can represent edges by IDs into a value-owned map.
Closures can still encapsulate state; they are not deeply copied. No borrow
checker, ownership or lifetime syntax, automatic dereference, or replacement
public Cell type is proposed. Removing public Ref must also cover typed and
unchecked evaluation, imports, macro-generated code and host-value escape
paths. The existing Ref examples below remain valid until the migration
lands. Do not remove closure capture or the non-Ref verification subset.

```monkey
let cell: Ref[i64] = ref(1);
let alias = cell;
alias.write(42);
cell.read(); // 42
let slots = [cell];
let change = fn(r: Ref[i64]) -> Unit { r.write(7) };
change(cell);
```

Ref[T] is an explicitly shared mutable cell. A normal assignment copies
the reference, not its payload. An immutable binding may still reference
a mutable cell; let mut controls rebinding the variable separately.
The operations ref(value), cell.read(), and cell.write(value)
are eager, evaluate arguments once in source order, and do not replace
collection.get(index). write() returns Unit. Nil and legacy Null are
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
static types cannot yet express general recursive Ref layouts. There is no automatic dereference, borrowing, or explicit lifetime syntax.

Ordinary value operations remain non-destructive. The reference is the
explicit boundary where updates may be observed through aliases. Nested
array/map/record path updates rebuild their value containers; there
is no implicit update through a Ref.
