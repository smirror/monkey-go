# Verifying scalar format calls

`format` takes a statically checked literal specifier. After ordinary method
resolution, the verifier handles primitive String, Bool, integer and literal
float receivers. A user-defined method named `format` is a regular call.

```monkey
fn label(s: String) { s != "猫" || s.format("3s") == "  猫" }
fn padded(id: i64) { id != -42 || id.format("05X") == "-002A" }
fn wrong(b: Bool) { b.format("") == "true" }
```

Save as `format.mk` and run `go run . verify --prove --function label format.mk`.
Repeat with `padded` and `wrong`; the latter fails at `false`.
For strings, padding counts UTF-8 decoding units, not bytes. A smaller
minimum width never truncates the original bytes. Integer formatting uses
mathematical magnitudes (including the minimum signed value), repeated
quotient and remainder, and ASCII bytes in the requested base. Padding
with zeros follows the sign. An empty specifier uses decimal for integers.

The verifier uses the runtime formatter for constant text and direct floating
literals; it does not infer a symbolic decimal expansion for arbitrary floats.
Unsupported formats and exhausted expansion budgets are not proofs. Recursion
in a symbolic string or integer query can also make the solver time out.
For runtime details see [Scalar formatting](standard-library.md#scalar-formatting).

Run `MONKEY_REQUIRE_Z3=1 go test -count=1 ./src/verify -run 'Test(ScalarFormat|SymbolicFormats|UnsupportedFloatFormat)'`
for exact bytes, padding, prior errors, solver witnesses and both engines.
