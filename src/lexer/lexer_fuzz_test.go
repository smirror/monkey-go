package lexer

import (
	"monkey-go/src/token"
	"testing"
)

func FuzzLexer(f *testing.F) {
	for _, input := range []string{
		"1.5 1e-3 1e+ 1.2.3",
		`f"{{{f"{x:04x}"}}} {"}"}"`, `f"{a[1:]:s}`, `f"{x:`, `f"\`, `f"bad }"`, `f"{x:{"`, `f"\q{x}"`,
		"", "let x = 1; x <= 2 && x != 0;", "// comment\r\n\tlet s = \"あ🙂\";",
		"a\x00b", "\xff+1", "\"unterminated\n🙂", "== != && || & |",
		"for i in range(3) { print(i); }", "\r\n\r\n", "\"\x00\xff\"",
		"for i in range(3) { if (i == 1) { continue; } break; }",
		"\"あ\\n\\\"🙂\\\\\"", "\"bad\\q\"", "\"unfinished\\", "/* /* nested */", "/* ok */ // /*",
	} {
		f.Add(input)
	}
	f.Fuzz(fuzzLexer)
}

func fuzzLexer(t *testing.T, input string) {
	// Keep individual cases cheap, including long runs of invalid bytes.
	if len(input) > 4096 {
		t.Skip()
	}
	l := NewWithFilename("source.mk", input)
	tok := l.NextToken()
	source := tok.Span.Source
	previousEnd := 0
	// Every non-EOF token must consume at least one byte.
	for i := 0; i <= len(input); i++ {
		checkSource(t, tok.Span.Source, source, input)
		checkFuzzTokenSpan(t, tok, previousEnd, len(input))
		if tok.Type == token.EOF {
			checkFuzzEOF(t, l, tok, len(input))
			return
		}
		if tok.Span.End.Offset == tok.Span.Start.Offset {
			t.Fatalf("non-EOF token did not consume input: %+v", tok)
		}
		previousEnd = tok.Span.End.Offset
		tok = l.NextToken()
	}
	t.Fatal("lexer did not reach EOF within the input-length token budget")
}

func checkFuzzTokenSpan(t *testing.T, tok token.Token, previousEnd, inputLength int) {
	t.Helper()
	span := tok.Span
	if span.Start.Offset < previousEnd {
		t.Fatalf("token range overlaps its predecessor: previous end=%d, token=%+v", previousEnd, tok)
	}
	if span.Start.Offset > span.End.Offset {
		t.Fatalf("token range ends before it starts: %+v", tok)
	}
	if span.End.Offset > inputLength {
		t.Fatalf("token range ends after the input: %+v", tok)
	}
	checkFuzzPosition(t, span.Start)
	checkFuzzPosition(t, span.End)
}

func checkFuzzPosition(t *testing.T, position token.Position) {
	t.Helper()
	if position.Line < 1 || position.Column < 1 {
		t.Fatalf("token coordinates must be one-based: %+v", position)
	}
}

func checkFuzzEOF(t *testing.T, l *Lexer, tok token.Token, inputLength int) {
	t.Helper()
	if tok.Span.Start.Offset != inputLength {
		t.Fatalf("EOF must be at the end of the input: %+v", tok)
	}
	if tok.Span.Start != tok.Span.End {
		t.Fatalf("EOF must have a zero-width range: %+v", tok)
	}
	if next := l.NextToken(); next != tok {
		t.Fatalf("EOF changed on repeated read: %+v then %+v", tok, next)
	}
}
