struct Date { year: i64, month: i64, day: i64 }
struct Instant { unixSeconds: i64 }
struct Duration { seconds: i64 }
struct Timezone { minutes: i64 }

const MIN_SECOND = -62135596800
const MAX_SECOND = 253402300799
let utc = Timezone { minutes: 0 }

fn checkedSeconds(n: i64) -> Result[i64, String] {
    if n < MIN_SECOND || n > MAX_SECOND { err("overflow") } else { ok(n) }
}

fn parseDate(text: String) -> Result[Date, String] {
    let (y, m, d) = timeParseDate(text)?
    ok(Date { year: y, month: m, day: d })
}

fn formatDate(date: Date) -> Result[String, String] {
    let text = f"{date.year:04d}-{date.month:02d}-{date.day:02d}"
    timeParseDate(text)?
    ok(text)
}

fn parseInstant(text: String) -> Result[Instant, String] {
    let n = checkedSeconds(timeParseInstant(text)?)?
    ok(Instant { unixSeconds: n })
}

fn formatInstant(instant: Instant, zone: Timezone) -> Result[String, String] {
    timeFormatInstant(checkedSeconds(instant.unixSeconds)?, zone.minutes)
}

fn dateAt(instant: Instant, zone: Timezone) -> Result[Date, String] {
    let text = formatInstant(instant, zone)?
    parseDate(text.split("T").first().unwrapOr(""))
}

fn add(instant: Instant, duration: Duration) -> Result[Instant, String] {
    let n = checkedSeconds(instant.unixSeconds)?
    if duration.seconds < MIN_SECOND - n || duration.seconds > MAX_SECOND - n {
        err("overflow")
    } else {
        ok(Instant { unixSeconds: n + duration.seconds })
    }
}

fn between(start: Instant, finish: Instant) -> Result[Duration, String] {
    let a = checkedSeconds(start.unixSeconds)?
    let b = checkedSeconds(finish.unixSeconds)?
    ok(Duration { seconds: b - a })
}

{
    "Date": Date,
    "Instant": Instant,
    "Duration": Duration,
    "Timezone": Timezone,
    "utc": utc,
    "parseDate": parseDate,
    "formatDate": formatDate,
    "parseInstant": parseInstant,
    "formatInstant": formatInstant,
    "dateAt": dateAt,
    "add": add,
    "between": between
}
