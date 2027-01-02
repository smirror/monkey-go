package jit

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"strings"
)

// Edits use half-open spans from the checked tree, including the argument
// of f. Never rewrite a declaration, callee or the call itself.
func alternatives(n ast.Node) []string {
	switch e := n.(type) {
	case *ast.IfExpression:
		return []string{branchText(e.Consequence), branchText(e.Alternative)}
	case *ast.InfixExpression:
		return []string{nodeText(e.Left), nodeText(e.Right), "0", "1", "true", "false"}
	case *ast.PrefixExpression:
		return []string{nodeText(e.Right), "0", "1"}
	case *ast.IntegerLiteral:
		return []string{"0", "1", "-1"}
	}
	return nil
}

func branchText(b *ast.BlockStatement) string {
	// Generated branches contain exactly one expression.
	return nodeText(b.Statements[0].(*ast.ExpressionStatement).Expression)
}

func nodeText(n ast.Node) string {
	s := n.Span()
	return s.Source.Text[s.Start.Offset:s.End.Offset]
}

func candidates(source string) []string {
	checked := engine.AnalyzeTypes("jit.mk", source)
	var edits []string
	ast.Rewrite(checked.Analysis.Program, func(n ast.Node) (ast.Node, bool) {
		s := n.Span()
		for _, text := range alternatives(n) {
			if len(text) < s.End.Offset-s.Start.Offset {
				edits = append(edits, source[:s.Start.Offset]+text+source[s.End.Offset:])
			}
		}
		return n, true
	})
	return edits
}

// Every accepted step strictly reduces bytes. Restart from the new AST so
// later edits never use stale spans or stale type information.
func reduceSource(source string, preserves func(string) bool) string {
	for {
		next := ""
		for _, candidate := range candidates(source) {
			if preserves(candidate) {
				next = candidate
				break
			}
		}
		if next == "" {
			return source
		}
		source = next
	}
}

// Test-only unsound optimization from #560. Replace the first e * 0 on
// the VM path. Pad to avoid shifting unrelated fault locations.
func discardProduct(checked *typecheck.Result, source string) string {
	changed := false
	ast.Rewrite(checked.Analysis.Program, func(n ast.Node) (ast.Node, bool) {
		if changed {
			return n, false
		}
		e, ok := n.(*ast.InfixExpression)
		if !ok || e.Operator != "*" {
			return n, true
		}
		zero, ok := e.Right.(*ast.IntegerLiteral)
		if ok && zero.Value == 0 {
			s := e.Span()
			source = source[:s.Start.Offset] + "0" + strings.Repeat(" ", len(nodeText(e))-1) + source[s.End.Offset:]
			changed = true
		}
		return n, !changed
	})
	return source
}
