package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"strconv"
	"strings"
)

const (
	_ int = iota
	LOWEST
	ASSIGN_PREC // = and compound assignments
	OR_PREC     // ||
	AND_PREC    // &&
	EQUALS      // ==
	LESSGREATER // <, <=, >, >=
	BIT_OR_PREC
	BIT_XOR_PREC
	BIT_AND_PREC
	SHIFT_PREC
	SUM     // +
	PRODUCT // *, /, %
	PREFIX  // -X or !X
	CALL    // myFunction(X)
	INDEX   // array[index]
)

var precedencs = map[token.TokenType]int{
	token.ASSIGN:          ASSIGN_PREC, // =
	token.PLUS_ASSIGN:     ASSIGN_PREC, // +=
	token.MINUS_ASSIGN:    ASSIGN_PREC, // -=
	token.ASTERISK_ASSIGN: ASSIGN_PREC, // *=
	token.SLASH_ASSIGN:    ASSIGN_PREC, // /=
	token.MODULO_ASSIGN:   ASSIGN_PREC, // %=
	token.BIT_AND_ASSIGN:  ASSIGN_PREC,
	token.BIT_OR_ASSIGN:   ASSIGN_PREC,
	token.BIT_XOR_ASSIGN:  ASSIGN_PREC,
	token.SHL_ASSIGN:      ASSIGN_PREC,
	token.SHR_ASSIGN:      ASSIGN_PREC,
	token.PIPE:            BIT_OR_PREC,
	token.BIT_XOR:         BIT_XOR_PREC,
	token.BIT_AND:         BIT_AND_PREC,
	token.SHL:             SHIFT_PREC,
	token.SHR:             SHIFT_PREC,
	token.OR:              OR_PREC,     // ||
	token.AND:             AND_PREC,    // &&
	token.EQ:              EQUALS,      // ==
	token.NOT_EQ:          EQUALS,      // !=
	token.LT:              LESSGREATER, // <
	token.GT:              LESSGREATER, // >
	token.LTE:             LESSGREATER, // <=
	token.GTE:             LESSGREATER, // >=
	token.PLUS:            SUM,         // +
	token.MINUS:           SUM,         // -
	token.SLASH:           PRODUCT,     // /
	token.ASTERISK:        PRODUCT,     // *
	token.MODULO:          PRODUCT,     // %
	token.LPAREN:          CALL,        // (
	token.LBRACKET:        INDEX,       // [
	token.DOT:             INDEX,       // .
	token.QUESTION:        INDEX,       // ?
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

type Parser struct {
	l *lexer.Lexer

	errors      []string
	diagnostics []Diagnostic
	loopDepth   int
	loopLabels  []ast.LoopLabel
	blockHeader bool // a bare brace terminates an unparenthesized control header

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}

func (p *Parser) registerPrefix(tokenType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)
	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parserIntegerLiteral)
	p.registerPrefix(token.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.INTERP_START, p.parseInterpolatedString)
	p.registerPrefix(token.COMPLEMENT, p.parsePrefixExpression)
	p.registerPrefix(token.BANG, p.parsePrefixExpression)
	p.registerPrefix(token.MINUS, p.parsePrefixExpression)
	p.registerPrefix(token.TRUE, p.parseBoolean)
	p.registerPrefix(token.FALSE, p.parseBoolean)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(token.IF, p.parseIfExpression)
	p.registerPrefix(token.MATCH, p.parseMatchExpression)
	p.registerPrefix(token.FUNCTION, p.parseFunctionExpression)
	p.registerPrefix(token.MACRO, p.parseMacroLiteral)
	p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
	p.registerPrefix(token.LBRACE, p.parseHashMapLiteral)

	p.infixParseFns = make(map[token.TokenType]infixParseFn)
	for op, precedence := range precedencs {
		if precedence == ASSIGN_PREC {
			p.registerInfix(op, p.parseAssignExpression)
		} else {
			p.registerInfix(op, p.parseInfixExpression)
		}
	}
	p.registerInfix(token.LPAREN, p.parseCallExpression)
	p.registerInfix(token.LBRACKET, p.parseIndexExpression)
	p.registerInfix(token.DOT, p.parseFieldExpression)
	p.registerInfix(token.QUESTION, p.parsePropagation)

	//2つトークンに読み込む。curTokenとpeekTokenの両方がセットされる。
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) peekError(t token.TokenType) {
	if p.peekTokenIs(token.ILLEGAL) {
		return // The lexer error was recorded when this token was read.
	}
	msg := fmt.Sprintf("expected next token to be %s, got %s instead.", t, p.peekToken.Type)
	p.addError(msg, p.peekToken)
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
	p.addLexicalError(p.peekToken)
}

func (p *Parser) ParseProgram() *ast.Program {
	start := p.curToken.Span
	program := &ast.Program{Statements: p.parseStatements(token.EOF)}
	p.locate(program, start)
	return program
}

// parseStatements is shared by the top level and nested blocks. Failed
// statements are omitted from the AST while parse errors remain available.
func (p *Parser) parseStatements(end token.TokenType) []ast.Statement {
	statements := []ast.Statement{}
	for !p.curTokenIs(token.EOF) && !p.curTokenIs(end) {
		if stmt := p.parseStatement(); stmt != nil {
			statements = append(statements, stmt)
		}
		p.nextToken()
	}
	return statements
}

func (p *Parser) parseStatement() ast.Statement {
	start := p.curToken.Span
	statement := p.parseStatementNode()
	p.locate(statement, start)
	return statement
}

func (p *Parser) parseStatementNode() ast.Statement {
	switch p.curToken.Type {
	case token.LET:
		return p.parseLetStatement()
	case token.CONST:
		return p.parseConstStatement()
	case token.FUNCTION:
		if p.peekTokenIs(token.IDENT) {
			return p.parseNamedCallableDeclaration()
		}
		return p.parseExpressionStatement()
	case token.MACRO:
		if p.peekTokenIs(token.IDENT) { return p.parseNamedMacroDeclaration() }
		return p.parseExpressionStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	case token.FOR:
		return p.parseForStatement(ast.LoopLabel{})
	case token.WHILE:
		return p.parseWhileStatement(ast.LoopLabel{})
	case token.BREAK, token.CONTINUE:
		return p.parseLoopControlStatement()
	default:
		return p.parseContextualStatement()
	}
}

func (p *Parser) parseContextualStatement() ast.Statement {
	if p.curTokenIs(token.IDENT) && p.curToken.Literal == "method" && p.receiverDeclarationStart() {
		return p.parseNamedCallableDeclaration()
	}
	if p.curTokenIs(token.IDENT) && p.curToken.Literal == "impl" {
		if declaration, ok := p.tryImpl(); ok {
			return declaration
		}
	}
	if p.typeAliasStart() {
		return p.parseTypeAlias()
	}
	if p.structDeclarationStart() {
		return p.parseStructDeclaration()
	}
	if p.enumDeclarationStart() {
		return p.parseEnumDeclaration()
	}
	if p.interfaceDeclarationStart() {
		return p.parseInterfaceDeclaration()
	}
	if p.curTokenIs(token.IDENT) && p.peekTokenIs(token.COLON) {
		return p.parseLabeledLoop()
	}
	return p.parseExpressionStatement()
}

// parseStatementValue parses an expression and consumes a trailing semicolon,
// if present, without advancing past the next statement.
func (p *Parser) parseStatementValue() ast.Expression {
	value := p.parseExpression(LOWEST)
	if value == nil {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return value
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

// moreListItems consumes a separator after an item. A single trailing
// comma leaves the closing delimiter for the caller to validate.
func (p *Parser) moreListItems(end token.TokenType) bool {
	if !p.peekTokenIs(token.COMMA) {
		return false
	}
	p.nextToken()
	return !p.peekTokenIs(end)
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.peekError(t)
		return false
	}
}

func (p *Parser) parseReturnStatement() ast.Statement {
	stmt := &ast.ReturnStatement{Token: p.curToken}

	switch p.peekToken.Type {
	case token.SEMICOLON:
		p.nextToken()
		return stmt
	case token.RBRACE, token.EOF:
		return stmt
	}

	p.nextToken()

	stmt.ReturnValue = p.parseStatementValue()
	if stmt.ReturnValue == nil {
		return nil
	}

	return stmt
}

func (p *Parser) parseExpressionStatement() ast.Statement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}

	stmt.Expression = p.parseStatementValue()
	if stmt.Expression == nil {
		return nil
	}

	return stmt
}

func (p *Parser) parseIdentifier() ast.Expression {
	// Reject the removed prefix rather than interpreting it as two
	// adjacent expressions. The word new is still an ordinary identifier.
	if p.curToken.Literal == "new" && p.peekTokenIs(token.IDENT) {
		p.addError("record construction no longer uses new; write Type { fields }", p.curToken)
		return nil
	}
	if record, chosen := p.tryRecordLiteral(); chosen {
		return record
	}
	return identifier(p.curToken)
}

func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	if t == token.ILLEGAL {
		return // Avoid duplicating the diagnostic for an invalid token.
	}
	msg := fmt.Sprintf("no prefix parse function for %s found", t)
	p.addError(msg, p.curToken)
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	start := p.curToken.Span
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	leftExp := prefix()
	if leftExp == nil {
		return nil
	}
	p.locate(leftExp, start)

	for !p.peekTokenIs(token.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}

		p.nextToken()

		leftExp = infix(leftExp)
		if leftExp == nil {
			return nil
		}
		p.locate(leftExp, start)
	}

	return leftExp
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.addError(fmt.Sprintf("could not parse %q as float", p.curToken.Literal), p.curToken)
		return nil
	}
	return &ast.FloatLiteral{Token: p.curToken, Value: value}
}

func (p *Parser) parserIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		if wide:=parseWideInteger(p.curToken);wide!=nil {
			return wide
		}
		text := p.curToken.Literal
		msg := fmt.Sprintf("could not parse %q as integer", text)
		if strings.HasPrefix(text, "0") && strings.Trim(text, "0123456789_") == "" && strings.ContainsAny(text, "89") {
			msg += ": leading zero means octal, remove leading zeros for decimal"
		}
		p.addError(msg, p.curToken)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	operator := p.curToken
	right := p.parseRightOperand(PREFIX)
	if right == nil {
		return nil
	}
	return &ast.PrefixExpression{
		Token:    operator,
		Operator: operator.Literal,
		Right:    right,
	}
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	return p.parseInfixExpressionWithPrecedence(left, p.curPrecedence())
}

func (p *Parser) parseAssignExpression(left ast.Expression) ast.Expression {
	return p.parseInfixExpressionWithPrecedence(left, p.curPrecedence()-1)
}

func (p *Parser) parseInfixExpressionWithPrecedence(left ast.Expression, precedence int) ast.Expression {
	operator := p.curToken
	right := p.parseRightOperand(precedence)
	if right == nil {
		return nil
	}
	return &ast.InfixExpression{
		Token:    operator,
		Operator: operator.Literal,
		Left:     left,
		Right:    right,
	}
}

func (p *Parser) parseRightOperand(precedence int) ast.Expression {
	p.nextToken()
	return p.parseExpression(precedence)
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedencs[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedencs[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.curToken, Value: p.curTokenIs(token.TRUE)}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	opening := p.curToken
	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return &ast.UnitLiteral{Token: opening}
	}
	p.nextToken()
	first := p.parseExpression(LOWEST)
	if first == nil {
		return nil
	}
	if p.peekTokenIs(token.COMMA) {
		return p.parseTupleLiteral(opening, first)
	}
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return first
}

func (p *Parser) parseIfExpression() ast.Expression {
	expression := &ast.IfExpression{Token: p.curToken}

	pattern, condition := p.parseConditionalHeader()
	expression.Condition = condition
	if expression.Condition == nil { return nil }

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Consequence = p.parseBlockStatement()

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()

		if p.peekTokenIs(token.IF) {
			p.nextToken()
			start := p.curToken.Span
			// Parse only the nested conditional. A following operator
			// belongs to the entire chain, not to the last alternative.
			nested := p.parseIfExpression()
			if nested == nil {
				return nil
			}
			p.locate(nested, start)
			expression.Alternative = p.expressionBlock(start, nested)
		} else {
			if !p.expectPeek(token.LBRACE) {
				return nil
			}
			expression.Alternative = p.parseBlockStatement()
		}
	}

	if pattern != nil {
		return conditionalMatch(expression, pattern, p.curToken)
	}
	return expression
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	restore := p.allowRecordLiteral()
	defer restore()
	block := &ast.BlockStatement{Token: p.curToken}

	p.nextToken()
	block.Statements = p.parseStatements(token.RBRACE)
	if p.curTokenIs(token.EOF) {
		p.addError("unterminated block: expected } before EOF", p.curToken)
	}
	p.locate(block, block.Token.Span)
	return block
}

func (p *Parser) parseFunctionExpression() ast.Expression {
	literalToken := p.curToken
	header, ok := p.parseCallableHeader(token.FUNCTION)
	if !ok {
		return nil
	}
	body := p.parseCallableBody()
	if body == nil {
		return nil
	}
	return &ast.FunctionLiteral{Token: literalToken, TypeParameters: header.typeParams,
		Parameters: header.params, ReturnType: header.result, Body: body}
}

func (p *Parser) parseFunctionParameters(callable token.TokenType) []*ast.Identifier {
	var identifiers []*ast.Identifier

	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return identifiers
	}

	names := make(map[string]bool)
	for {
		ident := p.parseCallableParameter(callable)
		if ident == nil {
			return nil
		}
		if callable == token.MACRO && names[ident.Value] {
			p.addError(fmt.Sprintf("duplicate macro parameter %q", ident.Value), ident.Token)
			return nil
		}
		names[ident.Value] = true
		identifiers = append(identifiers, ident)
		if !p.moreListItems(token.RPAREN) {
			break
		}
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return identifiers
}

func (p *Parser) parseCallableParameter(callable token.TokenType) *ast.Identifier {
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	ident := identifier(p.curToken)
	if callable == token.FUNCTION {
		ident = p.parseFunctionParameterModifiers(ident)
	}
	if p.peekTokenIs(token.COLON) {
		return p.parseParameterAnnotation(ident, callable)
	}
	return ident
}

// Contextual modifiers: fn(mut), fn(lazy), and let mut = ... remain valid names.
// The canonical combined order is lazy mut name.
func (p *Parser) parseFunctionParameterModifiers(ident *ast.Identifier) *ast.Identifier {
	byName := ident.Value == "lazy" && p.peekTokenIs(token.IDENT)
	if byName {
		p.nextToken()
		ident = identifier(p.curToken)
	}
	mutable := ident.Value == "mut" && p.peekTokenIs(token.IDENT)
	if mutable {
		p.nextToken()
		ident = identifier(p.curToken)
	}
	ident.ByName = byName
	ident.Mutable = mutable
	return ident
}

func (p *Parser) parseParameterAnnotation(ident *ast.Identifier, callable token.TokenType) *ast.Identifier {
	if callable != token.MACRO {
		p.nextToken() // colon
		p.nextToken()
		ident.Annotation = p.parseCallableParameterType()
		if ident.Annotation != nil { return ident }
		return nil
	}
	p.nextToken()
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	if p.curToken.Literal != "ident" {
		p.addError(fmt.Sprintf("unknown macro parameter annotation %q: expected ident", p.curToken.Literal), p.curToken)
		return nil
	}
	ident.IdentifierParameter = true
	return ident
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseCallArguments()
	return exp
}

func (p *Parser) parseCallArguments() []ast.Expression {
	return p.parseExpressionList(token.RPAREN)
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseExpressionList(end token.TokenType) []ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	var list []ast.Expression

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.moreListItems(end) {
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	if _, chained := left.(*ast.IndexExpression); chained {
		p.addError("chained subscripts are not supported; use comma-separated coordinates in one pair of brackets", p.curToken)
	}
	switch left.(type) {
	case *ast.Identifier, *ast.FieldExpression:
		if candidate := p.tryTypeArgumentCall(left); candidate != nil {
			return candidate
		}
	}
	return p.parseValueIndex(left)
}

func (p *Parser) parseValueIndex(left ast.Expression) ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	bracket := p.curToken
	if p.peekTokenIs(token.COLON) {
		return p.parseSlice(left, bracket, nil)
	}
	p.nextToken()
	first := p.parseExpression(LOWEST)
	if first == nil {
		return nil
	}
	if p.peekTokenIs(token.COLON) {
		return p.parseSlice(left, bracket, first)
	}
	return p.parseIndexCoordinates(left, bracket, first)
}

func (p *Parser) parseIndexCoordinates(left ast.Expression, bracket token.Token, first ast.Expression) ast.Expression {
	exp := &ast.IndexExpression{Token: bracket, Left: left, Index: first}
	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		index := p.parseExpression(LOWEST)
		if index == nil {
			return nil
		}
		exp.AdditionalIndices = append(exp.AdditionalIndices, index)
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return exp
}

func (p *Parser) parseHashMapLiteral() ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	hashMap := &ast.HashMapLiteral{Token: p.curToken}

	for !p.peekTokenIs(token.RBRACE) {
		p.nextToken()
		key := p.parseExpression(LOWEST)

		if !p.expectPeek(token.COLON) {
			return nil
		}

		p.nextToken()
		value := p.parseExpression(LOWEST)

		if key == nil { return nil }
		if value == nil { return nil }
		hashMap.Pairs = append(hashMap.Pairs, ast.HashLiteralPair{Key:key, Value:value})

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return hashMap
}
