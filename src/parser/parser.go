package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"strconv"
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

var precedences = map[token.TokenType]int{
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

type Parser struct {
	angles []int
	l      *lexer.Lexer

	errors      []string
	diagnostics []Diagnostic
	holes       []*ast.HoleExpression
	bodyKind    bodyKind
	loopDepth   int
	loopLabels  []ast.LoopLabel
	blockHeader bool // a bare brace terminates an unparenthesized control header

	curToken  token.Token
	peekToken token.Token
}

func prefixParseFn(t token.TokenType) func(*Parser) ast.Expression {
	switch t {
	case token.IDENT:
		return (*Parser).parseIdentifier
	case token.QUESTION:
		return (*Parser).parseHoleExpression
	case token.COMPLEMENT, token.BANG, token.MINUS:
		return (*Parser).parsePrefixExpression
	case token.LPAREN:
		return (*Parser).parseGroupedExpression
	}
	return blockParseFn(t)
}

func blockParseFn(t token.TokenType) func(*Parser) ast.Expression {
	switch t {
	case token.IF:
		return (*Parser).parseIfExpression
	case token.MATCH:
		return (*Parser).parseMatchExpression
	case token.FUNCTION:
		return (*Parser).parseFunctionExpression
	case token.MACRO:
		return (*Parser).parseMacroLiteral
	}
	return literalParseFn(t)
}

func literalParseFn(t token.TokenType) func(*Parser) ast.Expression {
	switch t {
	case token.INT:
		return (*Parser).parserIntegerLiteral
	case token.FLOAT:
		return (*Parser).parseFloatLiteral
	case token.STRING:
		return (*Parser).parseStringLiteral
	case token.INTERP_START:
		return (*Parser).parseInterpolatedString
	case token.TRUE, token.FALSE:
		return (*Parser).parseBoolean
	case token.LBRACKET:
		return (*Parser).parseArrayLiteral
	case token.LBRACE:
		return (*Parser).parseHashMapLiteral
	}
	return nil
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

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
	program := &ast.Program{}
	program.Statements = p.parseStatements(token.EOF, program)
	p.checkExportDeclarations(program)
	p.locate(program, start)
	return program
}

// parseStatements is shared by the top level and nested blocks. Failed
// statements are omitted from the AST while parse errors remain available.
func (p *Parser) parseStatements(end token.TokenType, top *ast.Program) []ast.Statement {
	statements := []ast.Statement{}
	for !p.curTokenIs(token.EOF) && !p.curTokenIs(end) {
		if stmt := p.parseStatementOrExport(top); stmt != nil {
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
		if p.peekTokenIs(token.IDENT) {
			return p.parseNamedMacroDeclaration()
		}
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
	if p.importStart() {
		return p.parseImportStatement()
	}
	if p.deferStart() {
		return p.parseDeferStatement()
	}
	if p.curTokenIs(token.IDENT) && p.curToken.Literal == "method" && p.receiverDeclarationStart() {
		return p.parseNamedCallableDeclaration()
	}
	if p.curTokenIs(token.IDENT) && p.curToken.Literal == "impl" {
		if declaration, ok := p.tryImpl(); ok {
			return declaration
		}
	}
	return p.parseTypeOrExpressionStatement()
}

func (p *Parser) parseTypeOrExpressionStatement() ast.Statement {
	if p.typeDeclarationStart() {
		return p.parseTypeDeclaration()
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
	if p.bodyKind == deferBody {
		p.addError("return cannot leave a defer block", p.curToken)
	}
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

// Holes returns source occurrences before expansion can discard a macro
// definition or an unused argument. Like Diagnostics, it is read-only.
func (p *Parser) Holes() []*ast.HoleExpression { return p.holes }

func (p *Parser) parseHoleExpression() ast.Expression {
	question := p.curToken
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	if question.Span.End.Offset != p.curToken.Span.Start.Offset {
		p.addError("hole name must immediately follow '?'", p.curToken)
		return nil
	}
	hole := &ast.HoleExpression{Token: question, Name: p.curToken.Literal}
	p.holes = append(p.holes, hole)
	return hole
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
	prefix := prefixParseFn(p.curToken.Type)
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	left := prefix(p)
	for left != nil {
		p.locate(left, start)
		if p.peekTokenIs(token.LT) && precedence < INDEX {
			if candidate := p.typeArgumentSuffix(left); candidate != nil {
				left = candidate
				continue
			}
		}
		next, ok := precedences[p.peekToken.Type]
		if !ok || next <= precedence {
			return left
		}
		p.nextToken()
		left = p.parseExpressionSuffix(left, next)
	}
	return nil
}

// A computed callee can be specialized for a call, but unlike a type
// qualifier it cannot introduce an associated member with <...>.
func (p *Parser) typeArgumentSuffix(left ast.Expression) *ast.IndexExpression {
	switch left.(type) {
	case *ast.Identifier, *ast.FieldExpression:
		return p.tryTypeArgumentCall(left, true)
	case *ast.CallExpression, *ast.IndexExpression:
		return p.tryTypeArgumentCall(left, false)
	}
	return nil
}

func (p *Parser) parseExpressionSuffix(left ast.Expression, precedence int) ast.Expression {
	switch p.curToken.Type {
	case token.LPAREN:
		return p.parseCallExpression(left)
	case token.LBRACKET:
		return p.parseIndexExpression(left)
	case token.DOT:
		return p.parseFieldExpression(left)
	case token.QUESTION:
		return p.parsePropagation(left)
	}
	if precedence == ASSIGN_PREC {
		precedence-- // Assignment associates to the right.
	}
	return p.parseInfixExpressionWithPrecedence(left, precedence)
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
	value, err := strconv.ParseInt(p.integerText(), 0, 64)
	if err != nil {
		if wide := parseWideInteger(p.curToken); wide != nil {
			return wide
		}
		p.addError(fmt.Sprintf("could not parse %q as integer", p.curToken.Literal), p.curToken)
		return nil
	}
	return &ast.IntegerLiteral{Token: p.curToken, Value: value}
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
	if expression.Condition == nil {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Consequence = p.parseBlockStatement()

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()
		expression.Alternative = p.parseElseBranch()
		if expression.Alternative == nil {
			return nil
		}
	}

	if pattern != nil {
		return conditionalMatch(expression, pattern, p.curToken)
	}
	return expression
}

func (p *Parser) parseElseBranch() *ast.BlockStatement {
	if !p.peekTokenIs(token.IF) {
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		return p.parseBlockStatement()
	}
	p.nextToken()
	start := p.curToken.Span
	// A following operator belongs to the entire chain.
	nested := p.parseIfExpression()
	if nested == nil {
		return nil
	}
	p.locate(nested, start)
	return p.expressionBlock(start, nested)
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	restore := p.allowRecordLiteral()
	defer restore()
	block := &ast.BlockStatement{Token: p.curToken}

	p.nextToken()
	block.Statements = p.parseStatements(token.RBRACE, nil)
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
	body := p.parseCallableBody(functionBody)
	if body == nil {
		return nil
	}
	return &ast.FunctionLiteral{Token: literalToken, TypeParameters: header.typeParams,
		Parameters: header.params, ReturnType: header.result, Body: body}
}

// moreListItems consumes a comma but leaves the closing delimiter to its
// caller. Only call it after parsing an item, so empty elements stay invalid.
func (p *Parser) moreListItems(end token.TokenType) bool {
	if !p.peekTokenIs(token.COMMA) {
		return false
	}
	p.nextToken()
	if end == token.GT {
		return !p.angleCloserAhead()
	}
	return !p.peekTokenIs(end)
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
		if ident.Annotation != nil {
			return ident
		}
		return nil
	}
	p.nextToken()
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	if p.curToken.Literal == "expr" {
		return ident
	}
	if p.curToken.Literal != "ident" {
		p.addError(fmt.Sprintf("unknown macro parameter annotation %q: expected ident or expr", p.curToken.Literal), p.curToken)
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
	// Consecutive brackets continue one lookup path. Keeping all coordinates
	// together preserves short-circuit reads and single-evaluation updates.
	exp, chained := left.(*ast.IndexExpression)
	if chained && exp.Index != nil {
		exp.AdditionalIndices = append(exp.AdditionalIndices, first)
	} else {
		exp = &ast.IndexExpression{Token: bracket, Left: left, Index: first}
	}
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

		if key == nil {
			return nil
		}
		if value == nil {
			return nil
		}
		hashMap.Pairs = append(hashMap.Pairs, ast.HashLiteralPair{Key: key, Value: value})

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return hashMap
}
