export fn readBytes(path: String) -> Result<Array<u8>, String> {
    fsReadBytes(path)
}

export fn writeBytes(path: String, data: Array<u8>) -> Result<i64, String> {
    fsWriteBytes(path, data)
}
