package repl

import (
	"io"
	"monkey-go/src/lexer"
	"monkey-go/src/programio"
	"monkey-go/src/token"
	"strings"
)

// Read one complete REPL input, including optional multiline constructs.
func nextREPLSource(lines *programio.Lines, out io.Writer, input *strings.Builder) (string, bool, error) {
	prompt := PROMPT
	if input.Len() > 0 {
		prompt = CONTINUATION_PROMPT
	}
	if _, err := io.WriteString(out, prompt); err != nil {
		return "", true, err
	}

	line, present, err := lines.Next()
	if err != nil {
		return "", true, err
	}
	if !present {
		// Let the parser diagnose unfinished input at EOF with a source span.
		return input.String(), true, nil
	}
	if input.Len() == 0 && strings.EqualFold(strings.TrimSpace(line), "exit") {
		return "", true, nil
	}
	input.WriteString(line)
	input.WriteByte('\n')
	if needsMoreInput(input.String()) {
		return "", false, nil
	}

	source := input.String()
	input.Reset()
	return source, false, nil
}

// Use the same lexer as the parser so string escapes and nested comments
// cannot disagree with the REPL's multiline input detection.
func needsMoreInput(source string) bool {
	l := lexer.New(source)
	var balance inputBalance
	for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
		if tok.Type == token.ILLEGAL {
			return tok.Incomplete
		}
		balance.trackDelimiter(tok.Type)
	}
	return balance.needsMore()
}

type inputBalance struct {
	braces   int
	parens   int
	brackets int
}

func (b inputBalance) needsMore() bool {
	return b.braces > 0 || b.parens > 0 || b.brackets > 0
}

func (b *inputBalance) trackDelimiter(kind token.TokenType) {
	switch kind {
	case token.LBRACE, token.INTERP_START:
		b.braces++
	case token.RBRACE, token.INTERP_END:
		b.braces--
	case token.LPAREN:
		b.parens++
	case token.RPAREN:
		b.parens--
	case token.LBRACKET:
		b.brackets++
	case token.RBRACKET:
		b.brackets--
	}
}
