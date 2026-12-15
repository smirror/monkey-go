fn callI64(name: String, value: i64) -> Result[i64, String] {
    hostCallI64(name, value)
}

{"callI64": callI64}
