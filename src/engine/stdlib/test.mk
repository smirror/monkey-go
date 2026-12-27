export fn assert(condition: Bool, message: String) -> Result<Unit, String> {
    if condition { ok(()) } else { err(message) }
}

export fn equal<T>(actual: T, expected: T) -> Result<Unit, String> {
    assert(actual == expected, "values differ")
}
