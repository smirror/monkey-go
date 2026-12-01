# Pattern matching (#201, initial tagged-value slice)

```monkey
let item: Option[i64] = get([1, 2], 0);
match item {
    Some(value) => value + 1,
    None => 0,
};

let result: Result[i64, String] = err("not found");
match result {
    Ok(value) => { value },
    Err(message) => { print(message); 0 },
};
```

The subject is evaluated once. Arms are tried in source order. Each successful
arm has a fresh lexical scope; its bindings are immutable. The body may be an
expression or a block, and its last value is the match value. Return, break,
continue and runtime diagnostics propagate normally. There is no implicit
Option/Result unwrapping and no catch-all conversion of diagnostics to Err.

Patterns: Some(p), None, Ok(p), Err(p), scalar literals (including Bool,
Unit, strings and numbers), _, and a bare identifier binding. Tagged patterns
nest. Literal comparison follows existing exact numeric and structural
equality rules. An untyped non-exhaustive match produces a runtime diagnostic.
The static checker partitions the known subject type into tag/literal
regions, rejects missing cases and unreachable/incompatible arms, and
checks each payload binding against the matched type. Infinite scalar
domains need a wildcard or binding for the uncovered values. Known impossible
Result arms (Never payload) need not be matched.

The match keyword is reserved; existing variables named match must be
renamed. This implementation chooses match expressions rather than
switch/case; if-let shorthand, guards, Tuple/Enum/record patterns and
user-defined constructors remain separate work.
