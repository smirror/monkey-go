export fn delay<T>(compute: fn() -> Result<T, String>) -> fn() -> Result<T, String> {
    let mut cached: Option<Result<T, String>> = none()
    fn() -> Result<T, String> {
        if let Some(result) = cached {
            return result
        }
        // Re-entry or a previous diagnostic: don't start another computation.
        cached = some(err("lazy_busy"))
        let result = compute()
        cached = some(result)
        result
    }
}
