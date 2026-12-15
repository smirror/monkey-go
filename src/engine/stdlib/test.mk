fn assert(condition: Bool, message: String) -> Result[Unit, String] {
    if condition { ok(()) } else { err(message) }
}

fn equal[T](actual: T, expected: T) -> Result[Unit, String] {
    assert(actual == expected, "values differ")
}

{"assert": assert, "equal": equal}
