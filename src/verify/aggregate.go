package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type layout struct {
	name      string
	variants  [][]*types.Type
	recursive bool
	codecs    map[types.ID]collectionCodec
}

func (l layout) ctor(v int) string               { return fmt.Sprintf("%sc%d", l.name, v) }
func (l layout) selector(v, f int) string        { return fmt.Sprintf("%sf%d", l.ctor(v), f) }
func (l layout) test(v int, value string) string { return app("(_ is "+l.ctor(v)+")", value) }
func (l layout) field(v, f int, value string) string {
	out := app(l.selector(v, f), value)
	if len(l.codecs) > 0 {
		return l.codec(v, f).unpack(out)
	}
	return out
}
func (l layout) construct(v int, values []string) string {
	if len(values) == 0 {
		return l.ctor(v)
	}
	if len(l.codecs) > 0 {
		values = l.packFields(v, values)
	}
	return app(l.ctor(v), values...)
}

func all(parts ...string) string {
	switch len(parts) {
	case 0:
		return "true"
	case 1:
		return parts[0]
	default:
		return app("and", parts...)
	}
}

func (e *encoder) charge() error {
	e.budget--
	if e.budget < 0 {
		return fmt.Errorf("verification expansion limit exceeded")
	}
	return nil
}

func (e *encoder) register(t *types.Type) error {
	if t.Kind() == types.Defined {
		return e.register(t.DefinedBase())
	}
	if types.Equal(t, types.UnitType) || t.Kind() == types.Never {
		return nil
	}
	if i, pending := e.registering[t.ID()]; pending {
		e.joinLayouts(i)
		return nil
	}
	if _, ok := e.layouts[t.ID()]; ok {
		return nil
	}
	if e.registerAtomic(t) {
		return nil
	}
	if err := e.charge(); err != nil {
		return err
	}
	index := e.beginLayout(t)
	if err := e.registerComposite(t); err != nil {
		return err
	}
	return e.endLayout(index)
}

func (e *encoder) registerComposite(t *types.Type) error {
	switch t.Kind() {
	case types.Dynamic:
		return e.registerFields(t, e.dynamicVariants(t.DynamicContract()))
	case types.HashMap:
		return e.registerMap(t)
	case types.Array:
		return e.registerArray(t)
	case types.Tensor, types.Matrix:
		return e.registerDense(t)
	case types.Union:
		return e.registerUnion(t)
	case types.Struct:
		return e.registerStruct(t)
	default:
		return e.registerProductOrSum(t)
	}
}

func (e *encoder) registerProductOrSum(t *types.Type) error {
	var variants [][]*types.Type
	switch t.Kind() {
	case types.Tuple:
		variants = [][]*types.Type{t.Arguments()}
	case types.Enum:
		for _, variant := range t.Variants() {
			variants = append(variants, variant.Payload)
		}
	case types.None:
		variants = [][]*types.Type{nil}
	case types.Option:
		variants = [][]*types.Type{nil, {t.Arguments()[0]}}
	case types.Result:
		args := t.Arguments()
		variants = [][]*types.Type{{args[0]}, {args[1]}}
	default:
		return fmt.Errorf("unsupported verification type %s", t)
	}
	return e.registerFields(t, variants)
}

func (e *encoder) registerStruct(t *types.Type) error {
	if t.IsModuleNamespace() {
		return fmt.Errorf("module namespace values are unsupported")
	}
	var payload []*types.Type
	for i, field := range t.Fields() {
		// SMT constructors and updates do not model runtime shape checks.
		if t.FieldShape(i) != nil {
			return fmt.Errorf("record shape constraints are unsupported")
		}
		payload = append(payload, field.Type)
	}
	return e.registerFields(t, [][]*types.Type{payload})
}

func (e *encoder) registerUnion(t *types.Type) error {
	var variants [][]*types.Type
	for _, member := range t.Arguments() {
		if member.Kind() != types.None {
			variants = append(variants, []*types.Type{member})
			continue
		}
		if err := e.register(member); err != nil {
			return err
		}
		variants = append(variants, nil)
	}
	return e.registerFields(t, variants)
}

func (e *encoder) registerFields(t *types.Type, variants [][]*types.Type) error {
	if !types.Concrete(t) || len(variants) == 0 {
		return fmt.Errorf("open or invalid layout %s", t)
	}
	for _, fields := range variants {
		for _, field := range fields {
			if err := e.register(field); err != nil {
				return err
			}
		}
	}
	if e.layouts == nil {
		e.layouts = make(map[types.ID]layout)
	}
	e.layouts[t.ID()] = layout{name: fmt.Sprintf("d%d", len(e.layouts)), variants: variants}
	return nil
}

func (e *encoder) registerArray(t *types.Type) error {
	if !types.Concrete(t) {
		return fmt.Errorf("open array type")
	}
	if err := e.register(t.Arguments()[0]); err != nil {
		return err
	}
	if e.layouts == nil {
		e.layouts = make(map[types.ID]layout)
	}
	if e.pending[e.registering[t.ID()]].recursive {
		e.registerStorage(t, [][]*types.Type{nil, {t.Arguments()[0], t}})
		return nil
	}
	e.layouts[t.ID()] = layout{name: app("Seq", e.sort(t.Arguments()[0]))}
	return nil
}

func (e *encoder) sort(t *types.Type) string {
	if t.Kind() == types.Defined {
		return e.sort(t.DefinedBase())
	}
	if types.Equal(t, types.UnitType) || t.Kind() == types.Never {
		return "Bool"
	}
	if scalar(t) {
		return sortOf(t)
	}
	return e.layouts[t.ID()].name
}

// Cutoff placeholders are unconstrained but can occur only on unsafe paths.
func (e *encoder) placeholder(t *types.Type) string {
	if t.Kind() == types.Defined {
		return e.placeholder(t.DefinedBase())
	}
	if types.Equal(t, types.UnitType) {
		return "true"
	}
	if scalar(t) {
		return cutoffValue(t)
	}
	e.next++
	name := fmt.Sprintf("cut%d", e.next)
	fmt.Fprintf(&e.out, "(declare-const %s %s)\n", name, e.sort(t))
	return name
}

func (e *encoder) valid(t *types.Type, value string) (string, error) {
	if err := e.charge(); err != nil {
		return "", err
	}
	l := e.layouts[t.ID()]
	if l.recursive {
		return app("ok"+l.name, value), nil
	}
	switch t.Kind() {
	case types.Defined:
		return e.valid(t.DefinedBase(), value)
	case types.Integer:
		return inRange(value, t), nil
	case types.Float:
		return finiteFloat(value), nil
	case types.Boolean:
		return "true", nil
	case types.Unit:
		return value, nil
	case types.Never:
		return "false", nil
	case types.Tensor, types.Matrix:
		return e.validDense(t, value)
	}
	if t.Kind() == types.HashMap {
		return e.validMap(t, value)
	}
	if t.Kind() == types.Array {
		return e.validSequence(t, value)
	}
	return e.validFields(l, value)
}

func (e *encoder) validFields(l layout, value string) (string, error) {
	var cases []string
	for v, fields := range l.variants {
		var constraints []string
		for f, field := range fields {
			valid, err := e.valid(field, l.field(v, f, value))
			if err != nil {
				return "", err
			}
			constraints = append(constraints, valid)
		}
		cases = append(cases, app("=>", l.test(v, value), all(constraints...)))
	}
	return all(cases...), nil
}

func (e *encoder) equalValue(t *types.Type, a, b string) (string, error) {
	if err := e.charge(); err != nil {
		return "", err
	}
	switch t.Kind() {
	case types.Unit, types.Never:
		return "true", nil
	case types.Defined:
		return e.equalValue(t.DefinedBase(), a, b)
	case types.Float:
		return app("fp.eq", a, b), nil
	}
	if scalar(t) || t.Kind() == types.String {
		return app("=", a, b), nil
	}
	return e.equalComposite(t, a, b)
}

func (e *encoder) equalComposite(t *types.Type, a, b string) (string, error) {
	if identityOnly(t) || e.openDynamic(t) {
		return app("=", a, b), nil
	}
	l := e.layouts[t.ID()]
	if l.recursive {
		// Equality of identical SMT terms is sufficient for all valid values.
		// The recursive branch also equates e.g. -0.0 and 0.0.
		return app("or", app("=", a, b), app("eq"+l.name, a, b)), nil
	}
	if t.Kind() == types.Union {
		return e.equalUnionCases(t, a, t, b)
	}
	if t.Kind() == types.HashMap {
		return e.equalMap(t, a, b)
	}
	if t.Kind() == types.Array {
		return e.equalSequence(t, a, b)
	}
	return e.equalFields(l, a, b)
}

func (e *encoder) equalFields(l layout, a, b string) (string, error) {
	var cases []string
	for v, fields := range l.variants {
		constraints := []string{l.test(v, b)}
		for f, field := range fields {
			equal, err := e.equalValue(field, l.field(v, f, a), l.field(v, f, b))
			if err != nil {
				return "", err
			}
			constraints = append(constraints, equal)
		}
		cases = append(cases, app("=>", l.test(v, a), all(constraints...)))
	}
	return all(cases...), nil
}

func (e *encoder) record(n *ast.RecordLiteral, t *types.Type, env bindings) (term, error) {
	if t.Kind() != types.Struct {
		return term{}, unsupported(n, "record layout")
	}
	fields := t.Fields()
	values := make([]string, len(fields))
	var safe []string
	for _, field := range n.Fields {
		pos, expected, ok := t.FieldIndex(field.Name.Literal)
		if !ok || values[pos] != "" {
			return term{}, unsupported(n, "unknown or duplicate record initializer")
		}
		value, err := e.expression(field.Value, env)
		if err != nil {
			return term{}, err
		}
		value, err = e.widen(field.Value, value, expected)
		if err != nil {
			return term{}, err
		}
		values[pos] = value.value
		safe = append(safe, value.safe)
	}
	for _, value := range values {
		if value == "" {
			return term{}, unsupported(n, "missing record initializer")
		}
	}
	return e.result(t, e.layouts[t.ID()].construct(0, values), all(safe...)), nil
}

func (e *encoder) constructFields(n ast.Node, t *types.Type, variant int, expressions []ast.Expression, env bindings) (term, error) {
	l := e.layouts[t.ID()]
	if variant < 0 || variant >= len(l.variants) || len(expressions) != len(l.variants[variant]) {
		return term{}, unsupported(n, "aggregate constructor arity")
	}
	var values, safe []string
	for j, expr := range expressions {
		value, err := e.expression(expr, env)
		if err != nil {
			return term{}, err
		}
		value, err = e.widen(expr, value, l.variants[variant][j])
		if err != nil {
			return term{}, err
		}
		values = append(values, value.value)
		safe = append(safe, value.safe)
	}
	return e.result(t, l.construct(variant, values), all(safe...)), nil
}

func (e *encoder) tuple(n *ast.TupleLiteral, t *types.Type, env bindings) (term, error) {
	if t.Kind() != types.Tuple || n.ModuleExports {
		return term{}, unsupported(n, "tuple layout")
	}
	return e.constructFields(n, t, 0, n.Elements, env)
}

func (e *encoder) enumValue(n *ast.FieldExpression, expressions []ast.Expression, t *types.Type, env bindings) (term, error) {
	variant, _, ok := t.VariantIndex(n.Name.Literal)
	if !ok || !e.analysis.TypeMembers[n] || !types.Equal(e.nodeType(n), t) {
		return term{}, unsupported(n, "unresolved enum constructor")
	}
	return e.constructFields(n, t, variant, expressions, env)
}

func (e *encoder) field(n *ast.FieldExpression, t *types.Type, env bindings) (term, error) {
	if u, id := e.memberBinding(n); u != nil {
		return e.memberConstant(n, t, u, id)
	}
	if e.analysis.TypeMembers[n] {
		if tag := ast.TaggedConstructor(n); tag != "" {
			return e.tag(n, tag, nil, t, env)
		}
		if t.Kind() == types.Enum {
			return e.enumValue(n, nil, t, env)
		}
		return term{}, unsupported(n, "unsupported type member")
	}
	receiver, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	pos, expected, ok := receiver.typ.FieldIndex(n.Name.Literal)
	if !ok || !types.Equal(expected, t) {
		return term{}, unsupported(n, "record field lookup")
	}
	return e.result(t, e.layouts[receiver.typ.ID()].field(0, pos, receiver.value), receiver.safe), nil
}

func (e *encoder) pattern(p *ast.Pattern, t *types.Type, value string, env bindings) (string, error) {
	if err := e.charge(); err != nil {
		return "", err
	}
	// A binding matches every value; its statically narrowed descriptor
	// is a separate obligation on reads, not permission to skip this arm.
	switch p.Kind {
	case ast.WildcardPattern:
		return "true", nil
	case ast.BindingPattern:
		id := e.analysis.Declarations[p.Name]
		if id == 0 {
			return "", unsupported(p, "missing pattern binder")
		}
		narrowed, err := e.refine(p, term{value, "true", t}, e.bindingType(id))
		if err != nil {
			return "", err
		}
		env[id] = narrowed
		return "true", nil
	}
	if t.Kind() == types.Union {
		return e.unionPattern(p, t, value, env)
	}
	switch p.Kind {
	case ast.NonePattern, ast.SomePattern, ast.OkPattern, ast.ErrPattern:
		return e.tagPattern(p, t, value, env)
	case ast.LiteralPattern:
		literal, err := e.expression(p.Literal, env)
		if err != nil {
			return "", err
		}
		equal, err := e.equalAcross(t, value, literal.typ, literal.value)
		if err != nil {
			return "", err
		}
		return all(literal.safe, equal), nil
	case ast.TuplePattern:
		if t.Kind() != types.Tuple || len(t.Arguments()) != len(p.Elements) {
			return "false", nil
		}
		return e.productPattern(p, t, 0, value, env)
	case ast.StructPattern:
		return e.structPattern(p, t, value, env)
	case ast.EnumPattern:
		if t.Kind() != types.Enum || !types.Equal(t, e.nodeType(p)) {
			return "false", nil
		}
		v, _, ok := t.VariantIndex(p.Variant.Literal)
		if !ok {
			return "", unsupported(p, "enum pattern variant")
		}
		return e.productPattern(p, t, v, value, env)
	default:
		return "", unsupported(p, "unsupported pattern kind")
	}
}

func (e *encoder) productPattern(p *ast.Pattern, t *types.Type, v int, value string, env bindings) (string, error) {
	l := e.layouts[t.ID()]
	fields := l.variants[v]
	if len(fields) != len(p.Elements) {
		return "", unsupported(p, "pattern arity")
	}
	parts := []string{l.test(v, value)}
	for f, child := range p.Elements {
		part, err := e.pattern(child, fields[f], l.field(v, f, value), env)
		if err != nil {
			return "", err
		}
		parts = append(parts, part)
	}
	return all(parts...), nil
}
