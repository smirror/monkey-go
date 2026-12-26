fn map<T, U, E>(value: Result<T, E>, convert: fn(T) -> U) -> Result<U, E> {
    ok(convert(value?))
}

fn mapErr<T, E, F>(value: Result<T, E>, convert: fn(E) -> F) -> Result<T, F> {
    match value {
        Ok(x) => ok(x),
        Err(e) => err(convert(e)),
    }
}

{"map": map, "mapErr": mapErr}
