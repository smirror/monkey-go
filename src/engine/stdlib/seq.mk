fn fold[T, U](items: Iterator[T], initial: U, combine: fn(U, T) -> U) -> U {
    let mut acc = initial
    for item in items {
        acc = combine(acc, item)
    }
    acc
}

fn zip[A, B](left: [A], right: [B]) -> Iterator[(A, B)] {
    Iterator.unfold(0, fn(i) {
        some(((left.get(i)?, right.get(i)?), i + 1))
    })
}

{"fold": fold, "zip": zip}
