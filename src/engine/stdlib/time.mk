export struct Date { year: i64, month: i64, day: i64 }
export struct Instant { unixSeconds: i64 }
export struct Duration { seconds: i64 }
export struct Timezone { minutes: i64 }

const MIN_SECOND = -62135596800
const MAX_SECOND = 253402300799
export let utc = Timezone { minutes: 0 }

fn checkedSeconds(n: i64) -> Result<i64, String> {
    if n < MIN_SECOND || n > MAX_SECOND { err("overflow") } else { ok(n) }
}

export fn parseDate(text: String) -> Result<Date, String> {
    let (y, m, d) = timeParseDate(text)?
    ok(Date { year: y, month: m, day: d })
}

export fn formatDate(date: Date) -> Result<String, String> {
    let text = f"{date.year:04d}-{date.month:02d}-{date.day:02d}"
    timeParseDate(text)?
    ok(text)
}

export fn parseInstant(text: String) -> Result<Instant, String> {
    let n = checkedSeconds(timeParseInstant(text)?)?
    ok(Instant { unixSeconds: n })
}

export fn formatInstant(instant: Instant, zone: Timezone) -> Result<String, String> {
    timeFormatInstant(checkedSeconds(instant.unixSeconds)?, zone.minutes)
}

export fn dateAt(instant: Instant, zone: Timezone) -> Result<Date, String> {
    let text = formatInstant(instant, zone)?
    parseDate(text.split("T").first().unwrapOr(""))
}

export fn add(instant: Instant, duration: Duration) -> Result<Instant, String> {
    let n = checkedSeconds(instant.unixSeconds)?
    if duration.seconds < MIN_SECOND - n || duration.seconds > MAX_SECOND - n {
        err("overflow")
    } else {
        ok(Instant { unixSeconds: n + duration.seconds })
    }
}

export fn between(start: Instant, finish: Instant) -> Result<Duration, String> {
    let a = checkedSeconds(start.unixSeconds)?
    let b = checkedSeconds(finish.unixSeconds)?
    ok(Duration { seconds: b - a })
}
