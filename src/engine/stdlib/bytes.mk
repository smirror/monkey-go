fn u32LE(x: u32) -> [u8] {
    let high = x / 65536;
    [u8(x % 256), u8(x / 256 % 256), u8(high % 256), u8(high / 256)]
}

fn u32BE(x: u32) -> [u8] {
    let high = x / 65536;
    [u8(high / 256), u8(high % 256), u8(x / 256 % 256), u8(x % 256)]
}

fn assembleU32(b: [u8], i0: i64, i1: i64, i2: i64, i3: i64) -> u32? {
    let low = u32(b.get(i0)?) + u32(b.get(i1)?) * 256
    let high = u32(b.get(i2)?) + u32(b.get(i3)?) * 256
    some(low + high * 65536)
}

fn readU32LE(b: [u8]) -> u32? {
    if b.len() == 4 { assembleU32(b, 0, 1, 2, 3) } else { none() }
}

fn readU32BE(b: [u8]) -> u32? {
    if b.len() == 4 { assembleU32(b, 3, 2, 1, 0) } else { none() }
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
