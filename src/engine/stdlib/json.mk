export enum Value {
    Null,
    Boolean(Bool),
    Number(String),
    Text(String),
    List([Value]),
    Object([(String, Value)])
}

export fn decode(text: String) -> Result<Value, String> {
    jsonDecode(text, Value.Null)
}

export fn encode(value: Value) -> Result<String, String> {
    jsonEncode(value)
}
