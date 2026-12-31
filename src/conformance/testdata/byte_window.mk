// Research fixture only. Construct windows through whole and part.
struct ByteWindow { base: Array<u8>, start: i64, size: i64 }

fn whole(data: Array<u8>) -> ByteWindow {
    ByteWindow { base: data, start: 0, size: data.len() }
}

fn part(w: ByteWindow, start: i64, size: i64) -> Option<ByteWindow> {
    if start < 0 || size < 0 || start > w.size || size > w.size - start {
        return none()
    }
    if size == 0 { return some(whole([])) }
    some(ByteWindow { base: w.base, start: w.start + start, size: size })
}

fn owned(w: ByteWindow) -> Array<u8> {
    w.base[w.start:w.start + w.size]
}

// Same byte order and arithmetic as std:bytes, without a four-slot array.
fn readAt(data: Array<u8>, p: i64) -> Option<u32> {
    if p < 0 || p > data.len() - 4 { return none() }
    let low = u32(data.get(p + 3)?) + u32(data.get(p + 2)?) * 256
    let high = u32(data.get(p + 1)?) + u32(data.get(p)?) * 256
    some(low + high * 65536)
}

fn word(w: ByteWindow) -> Option<u32> {
    if w.size == 4 { readAt(w.base, w.start) } else { none() }
}
