// A captured HTTP response. This test never opens a connection.
let bytes = import("std:bytes")
let json = import("std:json")
let time = import("std:time")
let test = import("std:test")
let search = import("std:search")

struct Reply { status: i64, body: Array<u8> }

fn publishedAt(get: fn(String) -> Result<Reply, String>) -> Result<time.Instant, String> {
    let reply = get("latest-release")?
    if reply.status != 200 { return err("unexpected_status") }
    let payload = json.decode(bytes.decodeUTF8(reply.body)?)?
    if let json.Value.Object(fields) = payload {
        let field = search.find(fields.iter(), fn(pair) { pair[0] == "published_at" })
        if let Some((_, json.Value.Text(text))) = field { return time.parseInstant(text) }
    }
    err("expected_timestamp")
}

fn cached(key: String) -> Result<Reply, String> {
    if key != "latest-release" { return err("permission_denied") }
    let body = bytes.encodeUTF8("{\"name\":\"v1\",\"published_at\":\"2024-03-01T00:00:00+09:00\"}")?
    ok(Reply { status: 200, body: body })
}

fn test_release_time() -> Result<Unit, String> {
    let published = publishedAt(cached)?
    test.equal(time.formatInstant(published, time.utc)?, "2024-02-29T15:00:00Z")
}

fn test_response_errors() -> Bool {
    let redirect = Reply { status: 302, body: [255] }
    let broken = Reply { status: 200, body: [255] }
    let missing = Reply { status: 200, body: [123, 125] }
    publishedAt(fn(key) { ok(redirect) }) == err("unexpected_status") &&
    publishedAt(fn(key) { ok(broken) }) == err("invalid_utf8") &&
    publishedAt(fn(key) { ok(missing) }) == err("expected_timestamp")
}

fn test_transport_errors() -> Bool {
    for failure in ["permission_denied", "timeout", "cancelled", "too_large", "close_error"] {
        if publishedAt(fn(key) { err(failure) }) != err(failure) { return false }
    }
    true
}
