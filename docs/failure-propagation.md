# Checked Option/Result failure propagation (#270)

```monkey
let lookup = fn(xs: Array[i64], i: i64) -> Option[i64] {
    let value = get(xs, i)?;
    some(value + 1)
};
let read = fn(path: String) -> Result[String, String] {
    let content = read_file(path)?;
    ok(content)
};
```

Postfix ? evaluates its operand once, extracting Some/Ok payloads. None or
Err returns the original tagged value from the currently executing function.
A normal successful result must still be explicitly wrapped. An existing
runtime diagnostic (division by zero, I/O diagnostic, etc.) is not caught
or converted; recoverable failure tags remain distinct from diagnostics.

The operand must have a known Option or Result type (None is an absent
Option). The enclosing function must already have a known corresponding
tagged return type, from its explicit or contextual signature. For Result,
the error payload must be assignable to the enclosing error type; no
implicit error conversion is introduced. An inactive Never error type
adds no failure return. Option and Result cannot implicitly convert into
one another, and raw value-or-None unions are not automatically unwrapped.

The operator binds like an index/member access, tighter than prefix and
arithmetic operations. It works in function loops, match arms, and
expanded macros. Top-level, deferred and unresolved argument boundaries
are rejected in this first slice; a nested explicit function has its own
boundary. Unchecked interpretation rejects ? before evaluating its
operand. No changes to Compiler/VM, constraints, or result-type inference.
