// Package formatter normalizes horizontal spacing without evaluating macros.
package formatter

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"monkey-go/src/token"
	"strings"
)

// Format returns the original source on syntax errors or a changed token stream.
func Format(filename, source string) (string, []diagnostic.Diagnostic) {
	p := parser.New(lexer.NewWithFilename(filename, source))
	program := p.ParseProgram()
	if reports := p.Diagnostics(); len(reports) != 0 {
		return source, reports
	}
	// Normalize only the delimiter boundaries the parser identified. This
	// keeps the raw-token safety check strict for shifts and comparisons.
	original := source
	if normalized := genericSpacing(source, p.GenericDelimiters()); normalized != source {
		source = normalized
		p = parser.New(lexer.NewWithFilename(filename, source))
		program = p.ParseProgram()
		if reports := p.Diagnostics(); len(reports) != 0 {
			return original, reports
		}
	}
	f := printer{}
	f.markSpacing(program)
	f.angles = make(map[int]bool)
	for _, pos := range p.GenericDelimiters() {
		f.angles[pos] = true
	}
	f.out.Grow(len(source))
	input := lexer.New(source)
	for {
		t := input.NextTokenWithComments()
		f.emit(t)
		if t.Type == token.EOF {
			break
		}
	}
	result := f.out.String()
	if !sameTokens(source, result) {
		return original, []diagnostic.Diagnostic{{Kind: diagnostic.Syntax, Message: "formatting would change source tokens", Span: program.Span()}}
	}
	return result, nil
}

func genericSpacing(source string, angles []int) string {
	var out strings.Builder
	start, prev := 0, -1
	for _, pos := range angles {
		if source[pos] == '>' {
			if prev >= 0 && source[prev] == '>' && pos > prev+1 && strings.Trim(source[prev+1:pos], " \t") == "" {
				out.WriteString(source[start : prev+1])
				start = pos
			}
			if pos+1 < len(source) && source[pos+1] == '=' {
				out.WriteString(source[start : pos+1])
				out.WriteByte(' ')
				start = pos + 1
			}
		}
		prev = pos
	}
	if start == 0 {
		return source
	}
	out.WriteString(source[start:])
	return out.String()
}

// Prefix operators, map literals and slice colons need the parser's choice
// between syntactically identical tokens.
func (f *printer) markSpacing(program *ast.Program) {
	f.deferred = make(map[int]bool)
	tight := make(map[int]bool)
	ast.Rewrite(program, func(n ast.Node) (ast.Node, bool) {
		switch e := n.(type) {
		case *ast.ExpressionStatement:
			if e.Deferred {
				f.deferred[e.Token.Span.Start.Offset] = true
			}
		case *ast.PrefixExpression:
			tight[e.Token.Span.Start.Offset] = true
		case *ast.HoleExpression:
			tight[e.Token.Span.Start.Offset] = true
		case *ast.HashMapLiteral:
			tight[e.Token.Span.Start.Offset] = true
		case *ast.SliceExpression:
			tight[e.Token.Span.Start.Offset] = true
		case *ast.TypeExpression:
			// Only map braces need compact spacing; a type's ? is postfix.
			if e.Shorthand && spelling(e.Token) == token.LBRACE {
				tight[e.Token.Span.Start.Offset] = true
			}
		}
		return n, true
	})
	f.tight = tight
}

// Same-line decisions in the parser distinguish record literals and the
// ends of break/continue statements. Compare raw text, including comments.
func sameTokens(a, b string) bool {
	if a == b {
		return true
	}
	left, right := lexer.New(a), lexer.New(b)
	for {
		x, y := left.NextTokenWithComments(), right.NextTokenWithComments()
		if x.Span.Start.Line != y.Span.Start.Line {
			return false
		}
		if x.Type != y.Type || spelling(x) != spelling(y) {
			return false
		}
		if x.Type == token.EOF {
			return true
		}
	}
}

func spelling(t token.Token) string {
	return t.Span.Source.Text[t.Span.Start.Offset:t.Span.End.Offset]
}

type group struct {
	line, depth int
	compact     token.TokenType
}

type printer struct {
	out      strings.Builder
	prev     token.Token
	stack    []group
	angles   map[int]bool
	tight    map[int]bool
	deferred map[int]bool
}

func (f *printer) layout(t token.Token) (int, token.TokenType) {
	var top group
	if len(f.stack) > 0 {
		top = f.stack[len(f.stack)-1]
	}
	indent := top.depth
	switch t.Type {
	case token.RPAREN, token.RBRACKET, token.RBRACE:
		indent--
		f.stack = f.stack[:len(f.stack)-1]
	case token.LPAREN, token.LBRACKET, token.LBRACE:
		depth := top.depth
		if top.line != t.Span.Start.Line {
			depth++
		}
		next := group{line: t.Span.Start.Line, depth: depth}
		if f.tight[t.Span.Start.Offset] {
			next.compact = t.Type
		}
		f.stack = append(f.stack, next)
	}
	return indent, top.compact
}

func (f *printer) emit(t token.Token) {
	indent, compact := f.layout(t)
	gap := t.Span.Source.Text[f.prev.Span.End.Offset:t.Span.Start.Offset]
	if strings.ContainsAny(gap, "\r\n") {
		f.lineBreaks(gap, indent, t.Type)
	} else if f.space(t, compact) {
		f.out.WriteByte(' ')
	}
	f.out.WriteString(spelling(t))
	f.prev = t
}

func (f *printer) lineBreaks(gap string, indent int, kind token.TokenType) {
	// Keep blank lines verbatim. A space between CR and LF can separate
	// two logical line breaks, while a CRLF pair counts as one.
	f.out.WriteString(strings.Trim(gap, " \t"))
	if kind != token.EOF {
		f.out.WriteString(strings.Repeat("    ", indent))
	}
}

func (f *printer) space(t token.Token, compact token.TokenType) bool {
	next := t.Type
	if f.angles[t.Span.Start.Offset] {
		return false
	}
	if f.angles[f.prev.Span.Start.Offset] && (f.prev.Type == token.LT || next == token.LPAREN && strings.HasSuffix(f.prev.Literal, ">")) {
		return false
	}
	prev := f.prev.Type
	switch next {
	case token.EOF, token.COMMA, token.SEMICOLON, token.RPAREN, token.RBRACKET, token.DOT, token.COLON, token.INTERP_END, token.INTERP_MIDDLE, token.FORMAT_SPEC:
		return false
	case token.QUESTION:
		if !f.tight[t.Span.Start.Offset] {
			return false
		}
	case token.RBRACE:
		return prev != token.LBRACE && compact != token.LBRACE
	case token.LPAREN, token.LBRACKET:
		if f.deferred[f.prev.Span.Start.Offset] {
			return true
		}
		if attached(prev) {
			return false
		}
	}
	return f.spaceAfter(next, compact)
}

func (f *printer) spaceAfter(next, compact token.TokenType) bool {
	switch f.prev.Type {
	case token.INTERP_START, token.INTERP_MIDDLE:
		// Adjacent opening braces would escape the interpolation.
		return next == token.LBRACE
	case "", token.LPAREN, token.LBRACKET, token.DOT:
		return false
	case token.LBRACE, token.MINUS, token.BANG, token.COMPLEMENT, token.QUESTION:
		return !f.tight[f.prev.Span.Start.Offset]
	case token.COLON:
		return compact != token.LBRACKET
	}
	return true
}

func attached(t token.TokenType) bool {
	switch t {
	case token.IDENT, token.RPAREN, token.RBRACKET, token.RBRACE, token.STRING, token.INTERP_END, token.FUNCTION, token.MACRO, token.QUESTION:
		return true
	}
	return false
}
