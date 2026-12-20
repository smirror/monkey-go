fn find<T>(items: Iterator<T>, test: fn(T) -> Bool) -> T? {
    for item in items.filter(test) { return some(item) }
    none()
}

fn any<T>(items: Iterator<T>, test: fn(T) -> Bool) -> Bool {
    find(items, test).isSome()
}

fn all<T>(items: Iterator<T>, test: fn(T) -> Bool) -> Bool {
    for item in items {
        if !test(item) { return false }
    }
    true
}

{"find": find, "any": any, "all": all}
