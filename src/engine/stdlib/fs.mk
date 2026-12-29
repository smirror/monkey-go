export fn readBytes(path: String) -> Result<[u8], String> {
    fsReadBytes(path)
}

export fn writeBytes(path: String, data: [u8]) -> Result<i64, String> {
    fsWriteBytes(path, data)
}
