export fn andThen<T, U>(value: T?, next: fn(T) -> U?) -> U? {
    next(value?)
}

export fn map<T, U>(value: T?, convert: fn(T) -> U) -> U? {
    some(convert(value?))
}

export fn orElse<T>(value: T?, fallback: fn() -> T?) -> T? {
    if value.isSome() { value } else { fallback() }
}
