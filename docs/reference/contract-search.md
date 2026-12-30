# Checking a proposed hole filling

For a file `withdraw.mk`:

```text
fn withdraw(balance:u64, amount:u64)->u64
requires { amount <= balance }
ensures(result) { result + amount == balance }
{ ?body }
```

```sh
./monkey synth --function withdraw withdraw.mk
./monkey synth --function withdraw --candidate 'balance - amount' --candidate 'amount - balance' withdraw.mk
```

The first command searches [bounded candidates](hole-candidates.md). The
second replaces that list with up to 32 expressions supplied by a person or
external generator (4096 bytes each). Both require exactly one hole in the
selected top-level function body. The tool parenthesizes each expression in
memory, rechecks the **entire** submission and calls the ordinary
[verifier](verification.md). It never writes the file or runs the program.
It grants no filesystem imports. This initial path uses inline contracts.

`balance - amount` verifies; `amount - balance` fails, with a Z3 model and
names for the input symbols. `failed` covers unsafe operations as well as a
false postcondition. A verified implication over contradictory requirements
is instead `inconsistent`. A missing postcondition is `no-contract`.
`unsupported`, `solver-unavailable`, `timeout` and `unknown` are not proofs.
The same limitations as ordinary verification apply; the tool does not
check that the postcondition is a complete specification of user intent.

`--candidate-timeout 2s` and `--timeout 10s` bound individual and total
solver time, including model and nonvacuity queries. The latter covers the
whole search; parsing and type checking are synchronous with deadlines
checked between steps. Success means the batch finished with at least one
`verified` candidate. Read each row before choosing. To adopt, replace
`?body` with `(balance - amount)` and run
`./monkey verify --function withdraw withdraw.mk`. Calling `withdraw(75,33)`
then returns 42 under both `run --types` and `run --engine=vm`.
