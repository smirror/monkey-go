fn andThen[T, U](value: T?, next: fn(T) -> U?) -> U? {
    next(value?)
}

{"andThen": andThen}
