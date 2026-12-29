export fn andThen<T, U>(value: Option<T>, next: fn(T) -> Option<U>) -> Option<U> {
    next(value?)
}

export fn map<T, U>(value: Option<T>, convert: fn(T) -> U) -> Option<U> {
    some(convert(value?))
}

export fn orElse<T>(value: Option<T>, fallback: fn() -> Option<T>) -> Option<T> {
    if value.isSome() { value } else { fallback() }
}
