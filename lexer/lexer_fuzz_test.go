package lexer

import (
	"monkey-go/token"
	"testing"
)

func FuzzLexer(f *testing.F) {
	for _, input := range []string{
		"", "let x = 1; x <= 2 && x != 0;", "// comment\r\n\tlet s = \"あ🙂\";",
		"a\x00b", "\xff+1", "\"unterminated\n🙂", "== != && || & |",
		"for i in range(3) { print(i); }", "\r\n\r\n", "\"\x00\xff\"",
		"for i in range(3) { if (i == 1) { continue; } break; }",
	} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		// Keep individual cases cheap, including long runs of invalid bytes.
		if len(input) > 4096 {
			t.Skip()
		}
		l := NewWithFilename("source.mk", input)
		var source *token.Source
		previousEnd := 0
		// Every non-EOF token must consume at least one byte.
		for i := 0; i <= len(input); i++ {
			tok := l.NextToken()
			if source == nil {
				source = tok.Span.Source
			}
			checkSource(t, tok.Span.Source, source, input)
			span := tok.Span
			if span.Start.Offset < previousEnd || span.Start.Offset > span.End.Offset || span.End.Offset > len(input) {
				t.Fatalf("invalid or overlapping token range: previous end=%d, token=%+v", previousEnd, tok)
			}
			if span.Start.Line < 1 || span.Start.Column < 1 || span.End.Line < 1 || span.End.Column < 1 {
				t.Fatalf("token coordinates must be one-based: %+v", tok)
			}
			if tok.Type == token.EOF {
				if span.Start.Offset != len(input) || span.Start != span.End {
					t.Fatalf("EOF must be a zero-width range at the end of the input: %+v", tok)
				}
				if next := l.NextToken(); next != tok {
					t.Fatalf("EOF changed on repeated read: %+v then %+v", tok, next)
				}
				return
			}
			if span.End.Offset == span.Start.Offset {
				t.Fatalf("non-EOF token did not consume input: %+v", tok)
			}
			previousEnd = span.End.Offset
		}
		t.Fatal("lexer did not reach EOF within the input-length token budget")
	})
}
