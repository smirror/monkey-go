package lexer

import (
	"testing"

	"monkey-go/src/token"
)

func TestNextToken(t *testing.T) {
	input := `
let five = 5;
let ten = 10;

let add = fn(x,y){
	x+y;
};

let result = add(five, ten);
!-/ *5;
5 < 10 > 5;

if (5<10){
	return true;
} else{
	return false;
}

10 == 10;
10 != 9;
"foobar"
"foo bar"
[1, 2];
{"foo": "bar"}
`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.LET, "let"},
		{token.IDENT, "five"},
		{token.ASSIGN, "="},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},

		{token.LET, "let"},
		{token.IDENT, "ten"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},

		{token.LET, "let"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.FUNCTION, "fn"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.SEMICOLON, ";"},

		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.IDENT, "result"},
		{token.ASSIGN, "="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.COMMA, ","},
		{token.IDENT, "ten"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},

		{token.BANG, "!"},
		{token.MINUS, "-"},
		{token.SLASH, "/"},
		{token.ASTERISK, "*"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},

		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.GT, ">"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},

		{token.IF, "if"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.TRUE, "true"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.ELSE, "else"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},

		{token.INT, "10"},
		{token.EQ, "=="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},

		{token.INT, "10"},
		{token.NOT_EQ, "!="},
		{token.INT, "9"},
		{token.SEMICOLON, ";"},

		{token.STRING, "foobar"},
		{token.STRING, "foo bar"},

		{token.LBRACKET, "["},
		{token.INT, "1"},
		{token.COMMA, ","},
		{token.INT, "2"},
		{token.RBRACKET, "]"},
		{token.SEMICOLON, ";"},

		{token.LBRACE, "{"},
		{token.STRING, "foo"},
		{token.COLON, ":"},
		{token.STRING, "bar"},
		{token.RBRACE, "}"},

		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}

	}
}

func TestCompoundAssignmentTokens(t *testing.T) {
	checkLocatedTokens(t, "+= -= *= /= + - * / %= %", []locatedToken{
		{token.PLUS_ASSIGN, "+=", pos(0, 1, 1), pos(2, 1, 3)},
		{token.MINUS_ASSIGN, "-=", pos(3, 1, 4), pos(5, 1, 6)},
		{token.ASTERISK_ASSIGN, "*=", pos(6, 1, 7), pos(8, 1, 9)},
		{token.SLASH_ASSIGN, "/=", pos(9, 1, 10), pos(11, 1, 12)},
		{token.PLUS, "+", pos(12, 1, 13), pos(13, 1, 14)},
		{token.MINUS, "-", pos(14, 1, 15), pos(15, 1, 16)},
		{token.ASTERISK, "*", pos(16, 1, 17), pos(17, 1, 18)},
		{token.SLASH, "/", pos(18, 1, 19), pos(19, 1, 20)},
		{token.MODULO_ASSIGN, "%=", pos(20, 1, 21), pos(22, 1, 23)},
		{token.MODULO, "%", pos(23, 1, 24), pos(24, 1, 25)},
		{token.EOF, "", pos(24, 1, 25), pos(24, 1, 25)},
	})
}

func TestLogicalOperators(t *testing.T) {
	input := `true && false;
true || false;`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.TRUE, "true"},
		{token.AND, "&&"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},

		{token.TRUE, "true"},
		{token.OR, "||"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},

		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestBitwiseAndLogicalOperators(t *testing.T) {
	tests := []struct {
		input string
		want  []token.Token
	}{
		{"&", []token.Token{{Type: token.BIT_AND, Literal: "&"}, {Type: token.EOF, Literal: ""}}},
		{"|", []token.Token{{Type: token.PIPE, Literal: "|"}, {Type: token.EOF, Literal: ""}}},
		{"&Ħ", []token.Token{{Type: token.BIT_AND, Literal: "&"}, {Type: token.ILLEGAL, Literal: "Ħ"}, {Type: token.EOF, Literal: ""}}},
		{"|ż", []token.Token{{Type: token.PIPE, Literal: "|"}, {Type: token.ILLEGAL, Literal: "ż"}, {Type: token.EOF, Literal: ""}}},
		{"&Ħ&&", []token.Token{{Type: token.BIT_AND, Literal: "&"}, {Type: token.ILLEGAL, Literal: "Ħ"}, {Type: token.AND, Literal: "&&"}, {Type: token.EOF, Literal: ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			for i, want := range tt.want {
				got := l.NextToken()
				if got.Type != want.Type || got.Literal != want.Literal {
					t.Fatalf("token[%d] got=%+v, want=%+v", i, got, want)
				}
			}
		})
	}
}

func TestStringEscapesAndCommentBoundaries(t *testing.T) {
	l := New("\"あ\\n\\t\\r\\\"\\\\🙂/* // */\" /* outer /* inner */ } */ 42 // /*\n / *")
	want := []token.Token{
		{Type: token.STRING, Literal: "あ\n\t\r\"\\🙂/* // */"},
		{Type: token.INT, Literal: "42"},
		{Type: token.SLASH, Literal: "/"},
		{Type: token.ASTERISK, Literal: "*"},
		{Type: token.EOF},
	}
	for _, expected := range want {
		got := l.NextToken()
		if got.Type != expected.Type || got.Literal != expected.Literal {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
	}
}

func TestForInTokens(t *testing.T) {
	input := `for i in range(2, 10) { print(i); }
for value in [1, 2] { print(value) }`
	tests := []token.Token{
		{Type: token.FOR, Literal: "for"},
		{Type: token.IDENT, Literal: "i"}, {Type: token.IN, Literal: "in"},
		{Type: token.IDENT, Literal: "range"}, {Type: token.LPAREN, Literal: "("},
		{Type: token.INT, Literal: "2"}, {Type: token.COMMA, Literal: ","},
		{Type: token.INT, Literal: "10"}, {Type: token.RPAREN, Literal: ")"},
		{Type: token.LBRACE, Literal: "{"},
		{Type: token.IDENT, Literal: "print"}, {Type: token.LPAREN, Literal: "("},
		{Type: token.IDENT, Literal: "i"}, {Type: token.RPAREN, Literal: ")"},
		{Type: token.SEMICOLON, Literal: ";"}, {Type: token.RBRACE, Literal: "}"},
		{Type: token.FOR, Literal: "for"},
		{Type: token.IDENT, Literal: "value"}, {Type: token.IN, Literal: "in"},
		{Type: token.LBRACKET, Literal: "["}, {Type: token.INT, Literal: "1"},
		{Type: token.COMMA, Literal: ","}, {Type: token.INT, Literal: "2"},
		{Type: token.RBRACKET, Literal: "]"},
		{Type: token.LBRACE, Literal: "{"}, {Type: token.IDENT, Literal: "print"},
		{Type: token.LPAREN, Literal: "("}, {Type: token.IDENT, Literal: "value"},
		{Type: token.RPAREN, Literal: ")"}, {Type: token.RBRACE, Literal: "}"},
		{Type: token.EOF, Literal: ""},
	}
	l := New(input)
	for i, want := range tests {
		got := l.NextToken()
		if got.Type != want.Type || got.Literal != want.Literal {
			t.Fatalf("token[%d]: got=%+v, want=%+v", i, got, want)
		}
	}
}

func TestLineCommentsWithForLoops(t *testing.T) {
	input := "for i in range(2, 4) { print(i); } // output: 2, 3\n10 / 2; // division is unaffected"
	want := []token.Token{
		{Type: token.FOR, Literal: "for"},
		{Type: token.IDENT, Literal: "i"}, {Type: token.IN, Literal: "in"},
		{Type: token.IDENT, Literal: "range"}, {Type: token.LPAREN, Literal: "("},
		{Type: token.INT, Literal: "2"}, {Type: token.COMMA, Literal: ","},
		{Type: token.INT, Literal: "4"}, {Type: token.RPAREN, Literal: ")"},
		{Type: token.LBRACE, Literal: "{"},
		{Type: token.IDENT, Literal: "print"}, {Type: token.LPAREN, Literal: "("},
		{Type: token.IDENT, Literal: "i"}, {Type: token.RPAREN, Literal: ")"},
		{Type: token.SEMICOLON, Literal: ";"}, {Type: token.RBRACE, Literal: "}"},
		{Type: token.INT, Literal: "10"}, {Type: token.SLASH, Literal: "/"},
		{Type: token.INT, Literal: "2"}, {Type: token.SEMICOLON, Literal: ";"},
		{Type: token.EOF, Literal: ""},
	}
	l := New(input)
	for i, expected := range want {
		got := l.NextToken()
		if got.Type != expected.Type || got.Literal != expected.Literal {
			t.Fatalf("token[%d]: got %+v, want %+v", i, got, expected)
		}
	}
}

func TestFloatAndIntegerTokenBoundaries(t *testing.T) {
	l := New("1.25+2e3-4/5")
	want := []token.Token{
		{Type: token.FLOAT, Literal: "1.25"},
		{Type: token.PLUS, Literal: "+"},
		{Type: token.FLOAT, Literal: "2e3"},
		{Type: token.MINUS, Literal: "-"},
		{Type: token.INT, Literal: "4"},
		{Type: token.SLASH, Literal: "/"},
		{Type: token.INT, Literal: "5"},
		{Type: token.EOF},
	}
	for _, expected := range want {
		got := l.NextToken()
		if got.Type != expected.Type || got.Literal != expected.Literal {
			t.Fatalf("got %+v, want %+v", got, expected)
		}
	}
}

func TestBitwiseLongestMatch(t *testing.T) {
	input := "&=|=^=<<=>>=<<>>~^&&||<=>= & = | ="
	l := New(input)
	for _, kind := range []token.TokenType{
		token.BIT_AND_ASSIGN, token.BIT_OR_ASSIGN, token.BIT_XOR_ASSIGN, token.SHL_ASSIGN, token.SHR_ASSIGN,
		token.SHL, token.SHR, token.COMPLEMENT, token.BIT_XOR, token.AND, token.OR, token.LTE, token.GTE,
		token.BIT_AND, token.ASSIGN, token.PIPE, token.ASSIGN,
	} {
		got := l.NextToken()
		if got.Type != kind || got.Literal != string(kind) {
			t.Fatalf("got %v, expected %s", got, kind)
		}
		if input[got.Span.Start.Offset:got.Span.End.Offset] != got.Literal {
			t.Fatal(got.Span)
		}
	}
	if got := l.NextToken(); got.Type != token.EOF {
		t.Fatal(got)
	}
}
