// expect-error type cannot assign String to i64
let test = import("std:test")
test.equal(42, "42")
