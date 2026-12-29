let test = import("std:test")
let seq = import("std:seq")
let option = import("std:option")
let math = import("std:math")
let bytes = import("std:bytes")
let csv = import("std:csv")
let json = import("std:json")
let regex = import("std:regex")
let time = import("std:time")
let host = import("std:host")

fn test_host_denied() -> Result<Unit, String> {
    test.equal(host.callI64("next", 41).errorValue(), some("permission_denied"))
}

fn test_fold() -> Bool {
    seq.fold(range(7).iter(), 0, fn(a, n) { a + 2 * n }) == 42
}

fn test_option() -> Result<Unit, String> {
    let n = option.andThen([21].first(), fn(x) { some(x * 2) })
    test.equal(n, some(42))
}

fn test_roots() -> Result<Unit, String> {
    test.equal(math.sqrt(9.0)?, 3.0)?
    test.assert(!math.sqrt(-1.0).isOk(), "negative argument accepted")
}

fn test_bytes() -> Result<Unit, String> {
    let n: u32 = 305419896
    test.equal(bytes.readU32LE(bytes.u32LE(n)), some(n))?
    test.equal(bytes.readU32BE(bytes.u32BE(n)), some(n))
}

fn test_csv() -> Result<Unit, String> {
    let rows = [["a,b", "日本語"], ["", "two\nlines"]]
    test.equal(csv.decode(csv.encode(rows)?)?, rows)
}

fn test_json() -> Result<Unit, String> {
    let text = `{"name":"言語","data":[null,9007199254740993,-0.00E+2]}`
    test.equal(json.encode(json.decode(text)?)?, text)
}

fn test_regex() -> Result<Unit, String> {
    test.assert(regex.isMatch(`^\p{Han}+$`, "\u{8A00}語")?, "expected Han text")?
    let groups: Array<Option<String>> = [some("x"), none(), some("")]
    test.equal(regex.captures("(a)?x()", "x")?, some(groups))?
    test.equal(regex.replaceFirst("x", "xx", "$1")?, "$1x")
}

fn test_time() -> Result<Unit, String> {
    let start = time.parseInstant("2024-03-01T00:00:00+09:00")?
    let later = time.add(start, time.Duration { seconds: 60 })?
    test.equal(time.between(start, later)?.seconds, 60)?
    let day = time.dateAt(start, time.utc)?
    test.equal(day, time.parseDate("2024-02-29")?)?
    test.equal(time.formatDate(day)?, "2024-02-29")
}
