package token

import "testing"

func TestStrictEvaluation(t *testing.T) {
	for _, op := range []string{"&", ">>", "+", "=="} {
		if !IsStrictBinary(op) {
			t.Fatal(op)
		}
	}
	for _, op := range []string{"=", "|=", "<<=", "%=", "||", "&&"} {
		if IsStrictBinary(op) {
			t.Fatal(op)
		}
	}
}

func TestOperatorFamilies(t *testing.T) {
	for _, op := range []string{"&", "|", "^", "<<", ">>"} {
		if !IsBitwise(op) || IsAssignment(op) {
			t.Fatal(op)
		}
		if CompoundOperator(op+"=") != op || !IsAssignment(op+"=") {
			t.Fatal(op)
		}
	}
}

func TestNonAssignmentOperators(t *testing.T) {
	for _, op := range []string{"<=", ">=", "!=", "==", "||", "&&", "~", ""} {
		if IsAssignment(op) || IsBitwise(op) {
			t.Fatal(op)
		}
	}
}

func TestTokenTypeUniqueness(t *testing.T) {
	tokens := []struct {
		name  string
		value TokenType
	}{
		{"ILLEGAL", ILLEGAL},
		{"EOF", EOF},
		{"IDENT", IDENT},
		{"INT", INT},
		{"STRING", STRING},
		{"ASSIGN", ASSIGN},
		{"PLUS", PLUS},
		{"MINUS", MINUS},
		{"BANG", BANG},
		{"ASTERISK", ASTERISK},
		{"SLASH", SLASH},
		{"MODULO", MODULO},
		{"BIT_AND", BIT_AND}, {"PIPE", PIPE}, {"BIT_XOR", BIT_XOR},
		{"COMPLEMENT", COMPLEMENT}, {"SHL", SHL}, {"SHR", SHR},
		{"BIT_AND_ASSIGN", BIT_AND_ASSIGN}, {"BIT_OR_ASSIGN", BIT_OR_ASSIGN},
		{"BIT_XOR_ASSIGN", BIT_XOR_ASSIGN}, {"SHL_ASSIGN", SHL_ASSIGN}, {"SHR_ASSIGN", SHR_ASSIGN},
		{"LT", LT},
		{"GT", GT},
		{"LTE", LTE},
		{"GTE", GTE},
		{"EQ", EQ},
		{"NOT_EQ", NOT_EQ},
		{"AND", AND},
		{"OR", OR},
		{"COMMA", COMMA},
		{"SEMICOLON", SEMICOLON},
		{"COLON", COLON},
		{"LPAREN", LPAREN},
		{"RPAREN", RPAREN},
		{"LBRACE", LBRACE},
		{"RBRACE", RBRACE},
		{"LBRACKET", LBRACKET},
		{"RBRACKET", RBRACKET},
		{"FUNCTION", FUNCTION},
		{"MACRO", MACRO},
		{"LET", LET},
		{"TRUE", TRUE},
		{"FALSE", FALSE},
		{"IF", IF},
		{"ELSE", ELSE},
		{"RETURN", RETURN},
		{"FOR", FOR},
		{"IN", IN},
		{"WHILE", WHILE},
		{"BREAK", BREAK},
		{"CONTINUE", CONTINUE},
	}

	seen := make(map[TokenType]string)
	for _, tt := range tokens {
		if tt.value == "" {
			t.Errorf("token %s has empty value", tt.name)
		}
		if prev, ok := seen[tt.value]; ok {
			t.Errorf("token %s has same value %q as %s", tt.name, tt.value, prev)
		}
		seen[tt.value] = tt.name
	}
}

func TestLookupIdentDistinguishesControlAndMacroKeywords(t *testing.T) {
	tests := []struct {
		input string
		want  TokenType
	}{
		{"macro", MACRO},
		{"break", BREAK},
		{"continue", CONTINUE},
		{"macroValue", IDENT},
		{"breaker", IDENT},
		{"continuation", IDENT},
		{"quote", IDENT},
		{"unquote", IDENT},
	}
	for _, tt := range tests {
		if got := LookupIdent(tt.input); got != tt.want {
			t.Errorf("LookupIdent(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
