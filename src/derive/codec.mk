// Input: a public struct name and (field name, is Bool) pairs in layout order.
let seq = import("std:seq")

struct Parts { index: i64, writes: String, guards: String, reads: String }

macro column(previous, expression) {
    let prefix = previous
    if prefix == "" { expression } else { prefix + ", " + expression }
}

fn addField(parts: Parts, field: Tuple<String, Bool>) -> Parts {
    let name = field[0]
    let flag = field[1]
    let access = f"value.{name}"
    let byte = f"data.get({parts.index})?"
    let write = if flag { f"if {access} {{ u8(1) }} else {{ u8(0) }}" } else { access }
    let guard = if flag { f"    if {byte} > 1 {{ return none() }}\n" } else { "" }
    let read = if flag { byte + " == 1" } else { byte }
    Parts {
        index: parts.index + 1,
        writes: column(parts.writes, write),
        guards: parts.guards + guard,
        reads: column(parts.reads, name + ": " + read)
    }
}

fn codec(name: String, fields: Array<Tuple<String, Bool>>) -> String {
    let empty = Parts { index: 0, writes: "", guards: "", reads: "" }
    let p = seq.fold(fields.iter(), empty, addField)
    let encode = f"fn encode(value: schema.{name}) -> Array<u8> {{\n    [{p.writes}]\n}}\n"
    let decode = f"fn decode(data: Array<u8>) -> Option<schema.{name}> {{\n"
    let size = f"    if data.len() != {p.index} {{ return none() }}\n"
    encode + decode + size + p.guards + f"    some(schema.{name} {{ {p.reads} }})\n}}\n"
}
