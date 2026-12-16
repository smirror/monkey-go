let host = import("std:host")
let mut seen = 0

fn identity(n: i64) { n }

fn checkedNext(n: i64) { host.callI64("next", n).unwrapOr(0) }

fn step(n: i64) {
    let next = checkedNext(n)
    seen += 1
    next + seen
}
