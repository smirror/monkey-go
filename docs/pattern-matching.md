# Tagged pattern matching (#201, initial implementation)

```monkey
let item: Option[i64] = get([1, 2], 0);
match item {
    Some(value) => value + 1,
    None => 0,
};

let result: Result[i64, String] = err("not found");
match result {
    Ok(value) => value,
    Err(message) => { print(message); 0 },
};
```

The subject is evaluated once; arms are tried in source order. Each arm has
a fresh lexical scope and immutable binders. A body may be an expression or
block; its value is the match result. Return, break, continue and runtime
diagnostics propagate. Supported patterns are Some(p), None, Ok(p), Err(p),
_, and a bare binding identifier. Nested tags are supported.

Static coverage partitions Option and Result tags and unions recursively,
rejecting missing cases and unreachable/incompatible arms. A Result arm
with Never payload is impossible. For direct indexing, match the raw
T | None value with None and a binding/wildcard. No implicit unwrapping.
Unchecked execution reports an unmatched subject as a runtime diagnostic.

The keyword match is reserved. Scalar literals, guards, tuple/enum/record
patterns and if-let shorthand are separate additions. Decisions 4 and 5
about constraint inference and annotation omission are unaffected.
