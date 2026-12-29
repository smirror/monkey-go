export struct Raw { quantity: i64, unitCents: i64 }

// Keep the constructor and payload pattern inside this module.
enum Seal { Checked(Raw) }
export type Validated Seal

export fn validate(raw: Raw) -> Result<Validated, String> {
    if raw.quantity <= 0 { return err("invalid_quantity") }
    if raw.unitCents < 0 { return err("negative_price") }
    if raw.unitCents > 9_223_372_036_854_775_807 / raw.quantity {
        return err("total_overflow")
    }
    ok(Validated(Seal.Checked(raw)))
}

export fn total(order: Validated) -> i64 {
    match underlying(order) {
        Seal.Checked(raw) => raw.quantity * raw.unitCents,
    }
}
