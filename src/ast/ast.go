package ast

import (
	"bytes"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
)

// The base Node interface
type Node interface {
	Span() token.Span
	TokenLiteral() string
	String() string
}

// All statement nodes implement this
type Statement interface {
	Node
	statementNode()
}

// All expression nodes implement this
type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	SourceLocation
	Statements []Statement
	// Exports lists explicit top-level export names in declaration order.
	// Only the module loader materializes the public namespace.
	Exports []token.Token
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

func (p *Program) String() string {
	var out bytes.Buffer

	for _, s := range p.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

type LetStatement struct {
	SourceLocation
	Token             token.Token // token.LET token
	Name              *Identifier
	Value             Expression
	Mutable           bool
	Constant          bool // const requires a folded initializer before execution
	ResolvedBinding   uint64
	FunctionGroupSize int // checked lowering only, set on the first declaration
	AssociatedType    *TypeExpression
	AssociatedName    token.Token
	AssociatedOwner   types.ID // checked nominal declaration identity
}

func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }
func (ls *LetStatement) String() string {
	if ls.AssociatedType != nil {
		return "impl " + ls.AssociatedType.String() + " {" + associatedMemberString(ls) + "}"
	}
	var out bytes.Buffer

	out.WriteString(ls.TokenLiteral() + " ")
	if ls.Mutable {
		out.WriteString("mut ")
	}
	out.WriteString(ls.Name.ParameterString())
	out.WriteString(" = ")

	if ls.Value != nil {
		out.WriteString(ls.Value.String())
	}

	out.WriteString(";")

	return out.String()
}

type ReturnStatement struct {
	SourceLocation
	Token       token.Token // 'return' token
	ReturnValue Expression
}

func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }
func (rs *ReturnStatement) String() string {
	var out bytes.Buffer

	out.WriteString(rs.TokenLiteral())

	if rs.ReturnValue != nil {
		out.WriteString(" ")
		out.WriteString(rs.ReturnValue.String())
	}

	out.WriteString(";")

	return out.String()
}

type ExpressionStatement struct {
	SourceLocation
	Token      token.Token
	Expression Expression
	Deferred   bool // Expression is a CallExpression registered for block exit.
}

type BreakStatement struct {
	SourceLocation
	Token token.Token
	Label LoopLabel
}

func (bs *BreakStatement) statementNode()       {}
func (bs *BreakStatement) TokenLiteral() string { return bs.Token.Literal }
func (bs *BreakStatement) String() string       { return bs.Label.controlString("break") }

type ContinueStatement struct {
	SourceLocation
	Token token.Token
	Label LoopLabel
}

func (cs *ContinueStatement) statementNode()       {}
func (cs *ContinueStatement) TokenLiteral() string { return cs.Token.Literal }
func (cs *ContinueStatement) String() string       { return cs.Label.controlString("continue") }

func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }
func (es *ExpressionStatement) String() string {
	if es.Deferred {
		if call, ok := es.Expression.(*CallExpression); ok {
			if fn, ok := call.Function.(*FunctionLiteral); ok && fn.DeferBody {
				return "defer { " + fn.Body.String() + " }"
			}
		}
		return "defer " + es.Expression.String()
	}
	if es.Expression != nil {
		return es.Expression.String()
	}

	return ""
}

// Expressions
type Identifier struct {
	SourceLocation
	Token               token.Token // token/IDENT
	Value               string
	Context             *SyntaxContext
	ModuleImport        bool            // Synthetic loader reference, never a user-level call.
	ByName              bool            // Only set on function parameters declared with lazy.
	Mutable             bool            // Only set on explicitly mutable parameters or loop binders.
	IdentifierParameter bool            // Only set on macro parameters declared with : ident.
	Annotation          *TypeExpression // Only set on typed declaration binders.
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string       { return i.Value }

// ParameterString includes modifiers and syntax annotations in a declaration.
func (i *Identifier) ParameterString() string {
	var prefix string
	if i.ByName {
		prefix = "lazy "
	}
	if i.Mutable {
		prefix += "mut "
	}
	if i.IdentifierParameter {
		return i.Value + ": ident"
	}
	return prefix + i.Value + annotationString(": ", i.Annotation)
}

// HoleExpression is a named expression placeholder, written ?name.
type HoleExpression struct {
	SourceLocation
	Token token.Token // the leading ?
	Name  string
}

func (h *HoleExpression) expressionNode()      {}
func (h *HoleExpression) TokenLiteral() string { return h.Token.Literal }
func (h *HoleExpression) String() string       { return "?" + h.Name }

// UnitLiteral represents the explicit expression ().
type UnitLiteral struct {
	SourceLocation
	Token token.Token
}

func (u *UnitLiteral) expressionNode()      {}
func (u *UnitLiteral) TokenLiteral() string { return u.Token.Literal }
func (u *UnitLiteral) String() string       { return "()" }

type IntegerLiteral struct {
	SourceLocation
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

type FloatLiteral struct {
	SourceLocation
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode()      {}
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FloatLiteral) String() string       { return fl.Token.Literal }

type PrefixExpression struct {
	SourceLocation
	Token    token.Token // 前置トークン
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	var out bytes.Buffer
	out.WriteString("(")
	out.WriteString(pe.Operator)
	out.WriteString(pe.Right.String())
	out.WriteString(")")

	return out.String()
}

type InfixExpression struct {
	SourceLocation
	Token    token.Token // 演算子トークン, for example +
	Left     Expression  // 左辺のノード
	Operator string      // 演算子
	Right    Expression  // 右辺のノード
}

func (oe *InfixExpression) expressionNode()      {}
func (oe *InfixExpression) TokenLiteral() string { return oe.Token.Literal }
func (oe *InfixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(oe.Left.String())
	out.WriteString(" " + oe.Operator + " ")
	out.WriteString(oe.Right.String())
	out.WriteString(")")

	return out.String()
}

type Boolean struct {
	SourceLocation
	Token token.Token
	Value bool
}

func (b *Boolean) expressionNode()      {}
func (b *Boolean) TokenLiteral() string { return b.Token.Literal }
func (b *Boolean) String() string       { return b.Token.Literal }

type IfExpression struct {
	SourceLocation
	Token       token.Token // 'if' token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *IfExpression) expressionNode()      {}
func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) String() string {
	var out bytes.Buffer

	out.WriteString("if")
	out.WriteString(ie.Condition.String())
	out.WriteString(" ")
	out.WriteString(ie.Consequence.String())
	if ie.Alternative != nil {
		out.WriteString("else")
		out.WriteString(ie.Alternative.String())
	}

	return out.String()
}

type ForInStatement struct {
	SourceLocation
	Token            token.Token // for
	Label            LoopLabel
	Variable         *Identifier // ordinary binding; nil for a product pattern
	Pattern          *Pattern
	PatternMutable   bool
	ResolvedBindings map[Symbol]uint64 // checked product binder identities
	Iterable         Expression
	Body             *BlockStatement
}

func (fs *ForInStatement) statementNode()       {}
func (fs *ForInStatement) TokenLiteral() string { return fs.Token.Literal }
func (fs *ForInStatement) String() string {
	var out bytes.Buffer
	out.WriteString(fs.Label.prefix() + "for ")
	if fs.Pattern != nil {
		if fs.PatternMutable {
			out.WriteString("mut ")
		}
		out.WriteString(fs.Pattern.String())
	} else if fs.Variable != nil {
		out.WriteString(fs.Variable.ParameterString())
	}
	out.WriteString(" in ")
	if fs.Iterable != nil {
		out.WriteString(fs.Iterable.String())
	}
	out.WriteString(" {")
	if fs.Body != nil {
		out.WriteString(fs.Body.String())
	}
	out.WriteString("}")
	return out.String()
}

type WhileStatement struct {
	SourceLocation
	Token     token.Token // while
	Label     LoopLabel
	Pattern   *Pattern // optional while let, tested against Condition
	Condition Expression
	Body      *BlockStatement
}

func (ws *WhileStatement) statementNode()       {}
func (ws *WhileStatement) TokenLiteral() string { return ws.Token.Literal }
func (ws *WhileStatement) String() string {
	var out bytes.Buffer
	out.WriteString(ws.Label.prefix() + "while ")
	if ws.Pattern != nil {
		out.WriteString("let " + ws.Pattern.String() + " = ")
	}
	if ws.Condition != nil {
		out.WriteString(ws.Condition.String())
	}
	out.WriteString(" {")
	if ws.Body != nil {
		out.WriteString(ws.Body.String())
	}
	out.WriteString("}")
	return out.String()
}

type BlockStatement struct {
	SourceLocation
	Token      token.Token
	Statements []Statement
}

func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }
func (bs *BlockStatement) String() string {
	var out bytes.Buffer

	for _, s := range bs.Statements {
		out.WriteString(s.String())
	}

	return out.String()
}

type FunctionLiteral struct {
	SourceLocation
	Token            token.Token       // 'fn' token
	TypeParameters   []*TypeExpression // declared names, separate from value parameters
	Parameters       []*Identifier
	ReturnType       *TypeExpression
	Contract         *Contract
	Body             *BlockStatement
	DeferBody        bool        // Synthetic closure for defer { ... }.
	CheckedSignature *types.Type // lowered callable template; nil in unchecked syntax
	LocalCaptures    []Symbol    // immutable selection on a checked function; nil keeps dynamic lookup
}

func (fl *FunctionLiteral) expressionNode()      {}
func (fl *FunctionLiteral) TokenLiteral() string { return fl.Token.Literal }

// FunctionDisplay is the runtime representation shared by both engines.

func FunctionDisplay(parameters []*Identifier, body *BlockStatement) string {
	params := make([]string, len(parameters))
	for i, p := range parameters {
		params[i] = p.ParameterString()
	}
	return "fn(" + strings.Join(params, ",") + "){\n" + body.String() + "\n}"
}

func (fl *FunctionLiteral) String() string {
	var out bytes.Buffer

	var params []string
	for _, p := range fl.Parameters {
		params = append(params, p.ParameterString())
	}

	out.WriteString(fl.TokenLiteral())
	if len(fl.TypeParameters) != 0 {
		out.WriteString("<" + typeStrings(fl.TypeParameters, ", ") + ">")
	}
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(")")
	out.WriteString(annotationString(" -> ", fl.ReturnType))
	if fl.Contract != nil {
		out.WriteString(fl.Contract.String())
		out.WriteString(" { " + fl.Body.String() + " }")
		return out.String()
	}
	out.WriteString(fl.Body.String())

	return out.String()
}

// MacroLiteral holds a syntax template whose parameters are replaced during expansion.
type MacroLiteral struct {
	SourceLocation
	Token      token.Token // 'macro' token
	Parameters []*Identifier
	Body       *BlockStatement
}

func (ml *MacroLiteral) expressionNode()      {}
func (ml *MacroLiteral) TokenLiteral() string { return ml.Token.Literal }
func (ml *MacroLiteral) String() string {
	var params []string
	for _, p := range ml.Parameters {
		params = append(params, p.ParameterString())
	}
	return ml.TokenLiteral() + "(" + strings.Join(params, ", ") + ") {" + ml.Body.String() + "}"
}

// MacroExpansion holds a hygienic template without a new control-flow boundary.
// Call is diagnostic metadata and is not part of the executable child tree.
type MacroExpansion struct {
	SourceLocation
	Body    *BlockStatement
	Call    *CallExpression
	Context *SyntaxContext
}

func (me *MacroExpansion) expressionNode()      {}
func (me *MacroExpansion) TokenLiteral() string { return "macro" }
func (me *MacroExpansion) String() string {
	if me.Body == nil {
		return "{}"
	}
	if len(me.Body.Statements) == 1 {
		if expression, ok := me.Body.Statements[0].(*ExpressionStatement); ok {
			return expression.String()
		}
	}
	return "{" + me.Body.String() + "}"
}

type CallExpression struct {
	SourceLocation
	Token              token.Token // '(' token
	Function           Expression  // Identifier or FunctionLiteral
	Arguments          []Expression
	ResolvedMethod     string      // private closure symbol, set by checked lowering only
	ConstrainedMethod  bool        // checked constrained/imported method, resolved by nominal receiver identity
	ConversionTarget   *types.Type // checked static scalar conversion, no runtime receiver
	NumericParseTarget *types.Type // checked Type.parse call, no runtime receiver
	TensorZerosTarget  *types.Type // checked numeric Tensor.zeros<T>, no runtime receiver
	TensorRankResult   *types.Type // inferred constructor result
	TensorNarrowTarget *types.Type // checked explicit Tensor rank conversion
	BuiltinTarget      string      // checked builtin constructor, independent of lexical value bindings
	CheckedSignature   *types.Type // checked callable instance, including receiver for methods
}

func (ce *CallExpression) expressionNode()      {}
func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }
func (ce *CallExpression) String() string {
	var out bytes.Buffer

	args := []string{}
	for _, a := range ce.Arguments {
		args = append(args, a.String())
	}

	out.WriteString(ce.Function.String())
	out.WriteString("(")
	out.WriteString(strings.Join(args, ", "))
	out.WriteString(")")

	return out.String()
}

type StringLiteral struct {
	SourceLocation
	Token token.Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return sl.Token.Literal }

type ArrayLiteral struct {
	SourceLocation
	Token    token.Token // the '[' token
	Elements []Expression
}

func (al *ArrayLiteral) expressionNode()      {}
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }
func (al *ArrayLiteral) String() string {
	var out bytes.Buffer

	var elements []string
	for _, el := range al.Elements {
		elements = append(elements, el.String())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}

type IndexExpression struct {
	SourceLocation
	Token             token.Token // The [ token
	Left              Expression
	Index             Expression        // first coordinate; nil for type-only call syntax
	AdditionalIndices []Expression      // remaining coordinates in the same lookup path
	TypeArguments     []*TypeExpression // explicit arguments, mutually exclusive with Index
}

func (ie *IndexExpression) expressionNode()      {}
func (ie *IndexExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IndexExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(ie.Left.String())
	if ie.Index == nil {
		return out.String() + "<" + typeStrings(ie.TypeArguments, ", ") + ">)"
	}
	out.WriteString("[")
	out.WriteString(ie.Index.String())
	for _, index := range ie.AdditionalIndices {
		out.WriteString(", ")
		out.WriteString(index.String())
	}
	out.WriteString("])")

	return out.String()
}

// Indices returns the coordinates of a single subscript in source order.
func (ie *IndexExpression) Indices() []Expression {
	if ie.Index == nil {
		return nil
	}
	indices := make([]Expression, 1, 1+len(ie.AdditionalIndices))
	indices[0] = ie.Index
	return append(indices, ie.AdditionalIndices...)
}

type HashLiteralPair struct{ Key, Value Expression }

// Pairs preserves source order, including repeated key expressions.
type HashMapLiteral struct {
	SourceLocation
	Token token.Token // the '{' token
	Pairs []HashLiteralPair
}

func (hl *HashMapLiteral) expressionNode()      {}
func (hl *HashMapLiteral) TokenLiteral() string { return hl.Token.Literal }
func (hl *HashMapLiteral) String() string {
	var out bytes.Buffer

	var pairs []string
	for _, pair := range hl.Pairs {
		pairs = append(pairs, pair.Key.String()+":"+pair.Value.String())
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}
