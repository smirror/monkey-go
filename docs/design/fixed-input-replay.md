# Fixed-input replay (#663)

`conformance.NewProfile(FixedInputs{...})` snapshots arguments, optional stdin,
raw virtual file contents, independent read/write grants and an optional fixed
`int64` clock. `Profile.Replay(file, source)` checks one submission, reports the
#659 initializer summary, then runs the checked interpreter and VM once each.
Each gets a fresh session, input cursor and file map. Runtime files never
supply module source. No OS root, process arguments, wall clock or arbitrary
host callback is inherited.

Use `import std.host as host; host.callI64("clock", 0)` to read the fixed
clock. Other selectors make comparison unsupported, whether the host grant
is absent (`Err(permission_denied)`) or clock-only (`Err(callback_failed)`). Randomness and
AOT I/O are listed in `Excluded`, not counted as passing routes. Static host
effects remain conservative (`Random`, `Unknown`, etc.), even for clock calls.

Check the replay error, then call `report.Compare(want)` with an independent
`Observation` as in `TestReplayFailure`. Following #658, check the value/type
or located first fault, and compare output, ordered logical reads/writes,
actual deferred invocation sites and final files. The full conformance
outcome also retains secondary diagnostics. Traces can contain fixture data.

`Profile.InputKey()` hashes the complete fixed inputs and grants in canonical
order. Use it **only as one component** of the selection audit key: a change
invalidates reuse, but equality does not establish safe reuse. Replay itself
never caches or replays a previous run's writes.
