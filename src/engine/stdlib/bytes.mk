fn u32LE(x: u32) -> [u8] {
    [u8(x & 255), u8((x >> 8) & 255), u8((x >> 16) & 255), u8(x >> 24)]
}

fn u32BE(x: u32) -> [u8] {
    u32LE(x).reverse()
}

fn readU32LE(b: [u8]) -> u32? {
    if b.len() != 4 { return none() }
    let low = u32(b.get(0)?) | (u32(b.get(1)?) << 8)
    some(low | (u32(b.get(2)?) << 16) | (u32(b.get(3)?) << 24))
}

fn readU32BE(b: [u8]) -> u32? {
    if b.len() != 4 { return none() }
    readU32LE(b.reverse())
}

{
    "encodeUTF8": bytesEncodeUTF8,
    "decodeUTF8": bytesDecodeUTF8,
    "sha256": bytesSHA256,
    "u32LE": u32LE,
    "u32BE": u32BE,
    "readU32LE": readU32LE,
    "readU32BE": readU32BE
}
