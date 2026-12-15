enum Value {
    Null,
    Boolean(Bool),
    Number(String),
    Text(String),
    List([Value]),
    Object([(String, Value)])
}

fn decode(text: String) -> Result[Value, String] {
    jsonDecode(text, Value.Null)
}

fn encode(value: Value) -> Result[String, String] {
    jsonEncode(value)
}

{"Value": Value, "decode": decode, "encode": encode}
