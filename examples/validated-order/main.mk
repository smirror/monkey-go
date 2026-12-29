let order = import("order.mk")

fn quote(raw: order.Raw) -> Result<i64, String> {
    let checked = order.validate(raw)?
    ok(order.total(checked))
}

print(quote(order.Raw { quantity: 2, unitCents: 21 }))
print(quote(order.Raw { quantity: 0, unitCents: 21 }))
