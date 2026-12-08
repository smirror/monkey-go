package verify

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strings"
)

type layout struct {
	name string
	variants [][]*types.Type
}

func (l layout) ctor(v int) string { return fmt.Sprintf("%sc%d",l.name,v) }
func (l layout) selector(v,f int) string { return fmt.Sprintf("%sf%d",l.ctor(v),f) }
func (l layout) test(v int,value string) string { return app("(_ is "+l.ctor(v)+")",value) }
func (l layout) field(v,f int,value string) string { return app(l.selector(v,f),value) }
func (l layout) construct(v int,values []string) string {
	if len(values)==0 { return l.ctor(v) }
	return app(l.ctor(v),values...)
}

func all(parts ...string) string {
	switch len(parts) {
	case 0: return "true"
	case 1: return parts[0]
	default: return app("and",parts...)
	}
}

func (e *encoder) charge() error {
	e.budget--
	if e.budget<0 {return fmt.Errorf("verification expansion limit exceeded")}
	return nil
}

// Register children before parents; the source language does not support
// recursive nominal layouts. Never encode an unresolved or unsupported type.
func (e *encoder) register(t *types.Type) error {
	if scalar(t) {
		if t.Kind()==types.Float {e.usesFloat=true}
		return nil
	}
	if _,ok:=e.layouts[t.ID()];ok {return nil}
	if err:=e.charge();err!=nil {return err}
	var variants [][]*types.Type
	switch t.Kind() {
	case types.Struct:
		if t.IsModuleNamespace() {return fmt.Errorf("module namespace values are unsupported")}
		fields:=t.Fields()
		var payload []*types.Type
		for _,field:=range fields {payload=append(payload,field.Type)}
		variants=[][]*types.Type{payload}
	case types.Tuple:
		variants=[][]*types.Type{t.Arguments()}
	case types.Enum:
		for _,variant:=range t.Variants() {variants=append(variants,variant.Payload)}
	default:
		return fmt.Errorf("unsupported verification type %s",t)
	}
	if !types.Concrete(t) || len(variants)==0 {return fmt.Errorf("open or invalid layout %s",t)}
	for _,fields:=range variants {
		for _,field:=range fields {if err:=e.register(field);err!=nil {return err}}
	}
	if e.layouts==nil {e.layouts=make(map[types.ID]layout)}
	l:=layout{fmt.Sprintf("d%d",len(e.layouts)),variants}
	e.layouts[t.ID()]=l
	var constructors []string
	for v,fields:=range variants {
		var selectors []string
		for f,field:=range fields {
			selectors=append(selectors,app(l.selector(v,f),e.sort(field)))
		}
		if len(selectors)==0 {constructors=append(constructors,"("+l.ctor(v)+")")} else {constructors=append(constructors,app(l.ctor(v),selectors...))}
	}
	fmt.Fprintf(&e.out,"(declare-datatype %s (%s))\n",l.name,strings.Join(constructors," "))
	return nil
}

func (e *encoder) sort(t *types.Type) string {
	if scalar(t) {return sortOf(t)}
	return e.layouts[t.ID()].name
}

// Cutoff placeholders are unconstrained but can occur only on unsafe paths.
func (e *encoder) placeholder(t *types.Type) string {
	if scalar(t) {return cutoffValue(t)}
	e.next++
	name:=fmt.Sprintf("cut%d",e.next)
	fmt.Fprintf(&e.out,"(declare-const %s %s)\n",name,e.sort(t))
	return name
}

func (e *encoder) valid(t *types.Type,value string) (string,error) {
	if err:=e.charge();err!=nil {return "",err}
	switch t.Kind() {
	case types.Integer: return inRange(value,t),nil
	case types.Float: return finiteFloat(value),nil
	case types.Boolean: return "true",nil
	}
	l:=e.layouts[t.ID()]
	var cases []string
	for v,fields:=range l.variants {
		var constraints []string
		for f,field:=range fields {
			valid,err:=e.valid(field,l.field(v,f,value));if err!=nil {return "",err}
			constraints=append(constraints,valid)
		}
		cases=append(cases,app("=>",l.test(v,value),all(constraints...)))
	}
	return all(cases...),nil
}

func (e *encoder) equalValue(t *types.Type,a,b string) (string,error) {
	if err:=e.charge();err!=nil {return "",err}
	if t.Kind()==types.Float {return app("fp.eq",a,b),nil}
	if scalar(t) {return app("=",a,b),nil}
	l:=e.layouts[t.ID()]
	var cases []string
	for v,fields:=range l.variants {
		constraints:=[]string{l.test(v,b)}
		for f,field:=range fields {
			equal,err:=e.equalValue(field,l.field(v,f,a),l.field(v,f,b));if err!=nil {return "",err}
			constraints=append(constraints,equal)
		}
		cases=append(cases,app("=>",l.test(v,a),all(constraints...)))
	}
	return all(cases...),nil
}

func (e *encoder) record(n *ast.RecordLiteral,t *types.Type,env bindings)(term,error){
	if t.Kind()!=types.Struct {return term{},unsupported(n,"record layout")}
	fields:=t.Fields()
	values:=make([]string,len(fields))
	var safe []string
	for _,field:=range n.Fields {
		pos,expected,ok:=t.FieldIndex(field.Name.Literal)
		if !ok || values[pos]!="" {return term{},unsupported(n,"unknown or duplicate record initializer")}
		value,err:=e.expression(field.Value,env);if err!=nil {return term{},err}
		if !types.Equal(expected,value.typ) {return term{},unsupported(field.Value,"record field type mismatch")}
		values[pos]=value.value
		safe=append(safe,value.safe)
	}
	for _,value:=range values {if value=="" {return term{},unsupported(n,"missing record initializer")}}
	return e.result(t,e.layouts[t.ID()].construct(0,values),all(safe...)),nil
}

func (e *encoder) constructFields(n ast.Node,t *types.Type,variant int,expressions []ast.Expression,env bindings)(term,error){
	l:=e.layouts[t.ID()]
	if variant<0 || variant>=len(l.variants) || len(expressions)!=len(l.variants[variant]) {return term{},unsupported(n,"aggregate constructor arity")}
	var values,safe []string
	for j,expr:=range expressions {
		value,err:=e.expression(expr,env);if err!=nil {return term{},err}
		if !types.Equal(value.typ,l.variants[variant][j]) {return term{},unsupported(expr,"aggregate payload type mismatch")}
		values=append(values,value.value)
		safe=append(safe,value.safe)
	}
	return e.result(t,l.construct(variant,values),all(safe...)),nil
}

func (e *encoder) tuple(n *ast.TupleLiteral,t *types.Type,env bindings)(term,error){
	if t.Kind()!=types.Tuple || n.ModuleExports {return term{},unsupported(n,"tuple layout")}
	return e.constructFields(n,t,0,n.Elements,env)
}

func (e *encoder) enumValue(n *ast.FieldExpression,expressions []ast.Expression,t *types.Type,env bindings)(term,error){
	variant,_,ok:=t.VariantIndex(n.Name.Literal)
	if !ok || !e.analysis.TypeMembers[n] || !types.Equal(e.analysis.Types[n],t) {return term{},unsupported(n,"unresolved enum constructor")}
	return e.constructFields(n,t,variant,expressions,env)
}

func (e *encoder) field(n *ast.FieldExpression,t *types.Type,env bindings)(term,error){
	if e.analysis.TypeMembers[n] {
		if t.Kind()==types.Enum {return e.enumValue(n,nil,t,env)}
		return term{},unsupported(n,"unsupported type member")
	}
	receiver,err:=e.expression(n.Left,env);if err!=nil {return term{},err}
	pos,expected,ok:=receiver.typ.FieldIndex(n.Name.Literal)
	if !ok || !types.Equal(expected,t) {return term{},unsupported(n,"record field lookup")}
	return e.result(t,e.layouts[receiver.typ.ID()].field(0,pos,receiver.value),receiver.safe),nil
}

func (e *encoder) tupleIndex(n *ast.IndexExpression,t *types.Type,env bindings)(term,error){
	if len(n.Indices())!=1 || e.analysis.TypeApplications[n] {return term{},unsupported(n,"only single constant tuple positions are supported")}
	receiver,err:=e.expression(n.Left,env);if err!=nil {return term{},err}
	if receiver.typ.Kind()!=types.Tuple {return term{},unsupported(n,"only constant tuple indexing is supported")}
	index,ok:=literalfit.IntegerValue(n.Index)
	if !ok || !index.IsInt64() {return term{},unsupported(n,"tuple index must be an i64 literal")}
	position,ok:=sequence.Position(len(receiver.typ.Arguments()),index.Int64())
	if !ok || !types.Equal(receiver.typ.Arguments()[position],t) {return term{},unsupported(n,"out-of-range or nonexact tuple index")}
	return e.result(t,e.layouts[receiver.typ.ID()].field(0,position,receiver.value),receiver.safe),nil
}

func (e *encoder) match(n *ast.MatchExpression,t *types.Type,env bindings)(term,error){
	subject,err:=e.expression(n.Subject,env);if err!=nil {return term{},err}
	var conditions []string
	var results []term
	for _,arm:=range n.Arms {
		local:=maps.Clone(env)
		condition,err:=e.pattern(arm.Pattern,subject.typ,subject.value,local);if err!=nil {return term{},err}
		value,err:=e.block(arm.Body,local,false,false);if err!=nil {return term{},err}
		if !types.Equal(value.typ,t) {return term{},unsupported(n,"match arms require exactly matching types")}
		conditions=append(conditions,condition)
		results=append(results,value)
	}
	value,safe:=e.placeholder(t),"false"
	for j:=len(results)-1;j>=0;j-- {
		value=e.define(e.sort(t),app("ite",conditions[j],results[j].value,value))
		safe=e.define("Bool",app("ite",conditions[j],results[j].safe,safe))
	}
	return e.result(t,value,app("and",subject.safe,safe)),nil
}

func (e *encoder) pattern(p *ast.Pattern,t *types.Type,value string,env bindings)(string,error){
	if err:=e.charge();err!=nil {return "",err}
	switch p.Kind {
	case ast.WildcardPattern: return "true",nil
	case ast.BindingPattern:
		id:=e.analysis.Declarations[p.Name]
		if id==0 || !types.Equal(t,e.analysis.BindingTypes[id]) {return "",unsupported(p,"pattern binder type mismatch")}
		env[id]=term{value,"true",t}
		return "true",nil
	case ast.LiteralPattern:
		literal,err:=e.expression(p.Literal,env);if err!=nil {return "",err}
		if !scalar(t) || !scalar(literal.typ) {return "",unsupported(p,"non-scalar pattern")}
		if types.Equal(t,literal.typ) {
			equal,err:=e.equalValue(t,value,literal.value);if err!=nil {return "",err}
			return app("and",literal.safe,equal),nil
		}
		if types.RuntimeNumeric(t) && types.RuntimeNumeric(literal.typ) {
			if t.Kind()==types.Integer && literal.typ.Kind()==types.Integer {return app("and",literal.safe,app("=",value,literal.value)),nil}
			return app("and",literal.safe,app("=",exactNumericReal(term{value,"true",t}),exactNumericReal(literal))),nil
		}
		return "",unsupported(p,"pattern literal type mismatch")
	case ast.TuplePattern:
		if t.Kind()!=types.Tuple {return "",unsupported(p,"tuple pattern layout")}
		return e.productPattern(p,t,0,value,env)
	case ast.EnumPattern:
		if t.Kind()!=types.Enum || !types.Equal(t,e.analysis.Types[p]) {return "",unsupported(p,"enum pattern layout")}
		v,_,ok:=t.VariantIndex(p.Variant.Literal)
		if !ok {return "",unsupported(p,"enum pattern variant")}
		return e.productPattern(p,t,v,value,env)
	default: return "",unsupported(p,"unsupported pattern kind")
	}
}

func (e *encoder) productPattern(p *ast.Pattern,t *types.Type,v int,value string,env bindings)(string,error){
	l:=e.layouts[t.ID()]
	fields:=l.variants[v]
	if len(fields)!=len(p.Elements) {return "",unsupported(p,"pattern arity")}
	parts:=[]string{l.test(v,value)}
	for f,child:=range p.Elements {
		part,err:=e.pattern(child,fields[f],l.field(v,f,value),env);if err!=nil {return "",err}
		parts=append(parts,part)
	}
	return all(parts...),nil
}
