# Filling typed holes

On a [named hole](type-checking.md#typed-holes), request a `quickfix` code
action. For `fn id<T>(x:T)->T { ?body }` the language server offers `x`.
For `fn withdraw(balance:u64,amount:u64)->u64 { ?body }`, both
`balance - amount` and `amount - balance` can type-check. **Type only**
means no promise of arithmetic safety or contract satisfaction. No solver or
program execution is involved.

Each action carries a `documentChanges` edit for the open version and the
selected occurrence only, even for repeated names. Apply only to that version;
request fresh actions after an edit. Parentheses preserve precedence. The
server analyzes each trial in an isolated overlay, then rechecks the live
document on `didChange`. A stale version in a request returns `ContentModified`.

The search uses exact-type eager locals (including parameters, patterns and
loop bindings), not globals, delayed arguments or user function calls. It
visits leaves before one operation: a local enum constructor with zero, one
or two local payloads, or `+`, `-`, `*` on same-width integers. Names sort
lexically, variants by arity then declaration order. It considers up to 24
locals and rechecks at most 64 trials. The API returns up to 32 results and
reports budget truncation; the editor requests 16. Missing expected types,
other errors, unsupported terms or an exhausted budget can leave the action
list empty. This is not a proof that no implementation exists.
