export let encodeUTF8 = bytesEncodeUTF8
export let decodeUTF8 = bytesDecodeUTF8
export let sha256 = bytesSHA256

export fn u32LE(x: u32) -> Array<u8> {
    let high = x / 65536;
    [u8(x % 256), u8(x / 256 % 256), u8(high % 256), u8(high / 256)]
}

export fn u32BE(x: u32) -> Array<u8> {
    let high = x / 65536;
    [u8(high / 256), u8(high % 256), u8(x / 256 % 256), u8(x % 256)]
}

fn assembleU32(b: Array<u8>, i0: i64, i1: i64, i2: i64, i3: i64) -> Option<u32> {
    let low = u32(b.get(i0)?) + u32(b.get(i1)?) * 256
    let high = u32(b.get(i2)?) + u32(b.get(i3)?) * 256
    some(low + high * 65536)
}

export fn readU32LE(b: Array<u8>) -> Option<u32> {
    if b.len() == 4 { assembleU32(b, 0, 1, 2, 3) } else { none() }
}

export fn readU32BE(b: Array<u8>) -> Option<u32> {
    if b.len() == 4 { assembleU32(b, 3, 2, 1, 0) } else { none() }
}
