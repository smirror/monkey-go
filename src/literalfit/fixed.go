// Package literalfit implements contextual numeric literal fitting shared
// by the checker, interpreter lowering, and compile-time evaluation.
package literalfit

import (
	"fmt"
	"math"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strconv"
)

// NumericLiteral reports the source forms that may adopt an expected width.
// A computed expression or a variable is deliberately never a literal.
func NumericLiteral(expr ast.Expression) bool {
	switch n:=expr.(type) {
	case *ast.IntegerLiteral,*ast.FloatLiteral:
		return true
	case *ast.PrefixExpression:
		if n.Operator=="-" {
			switch n.Right.(type) {
			case *ast.IntegerLiteral,*ast.FloatLiteral:
				return true
			}
		}
	}
	return false
}

// Fixed returns a width-preserving literal if the source form can fit the
// expected type. Decimal f32 text is rounded directly to binary32.
func Fixed(expr ast.Expression, expected *types.Type) (*ast.FixedLiteral,error) {
	if !types.FixedNumeric(expected) || !NumericLiteral(expr) {
		return nil,nil
	}
	sign:=int64(1)
	source:=expr
	if prefix,ok:=expr.(*ast.PrefixExpression);ok {
		sign=-1
		source=prefix.Right
	}
	out:=&ast.FixedLiteral{Descriptor:expected}
	switch n:=source.(type) {
	case *ast.IntegerLiteral:
		// The parser's positive integer literal is at most MaxInt64.
		value:=n.Value*sign
		if expected.Kind()==types.Integer {
			if !types.IntegerFits(expected,value) {
				return nil,fmt.Errorf("integer literal out of range for %s",expected)
			}
			out.Integer=value
			out.Token=token.Token{Type:token.INT,Literal:strconv.FormatInt(value,10),Span:expr.Span()}
		} else {
			f,accuracy:=new(big.Float).SetInt64(value).Float32()
			if accuracy!=big.Exact {
				return nil,fmt.Errorf("integer literal is not exactly representable as f32")
			}
			if value==0 && sign<0 {
				f=float32(math.Copysign(0,-1))
			}
			out.Float=f
			out.Token=token.Token{Type:token.FLOAT,Literal:strconv.FormatFloat(float64(f),'g',-1,32),Span:expr.Span()}
		}
	case *ast.FloatLiteral:
		if !types.Equal(expected,types.F32) {
			return nil,nil // float-to-integer needs explicit conversion
		}
		text:=n.Token.Literal
		if text=="" {
			text=strconv.FormatFloat(n.Value,'g',-1,64)
		}
		if sign<0 {
			text="-"+text
		}
		value,err:=strconv.ParseFloat(text,32)
		if err!=nil || math.IsNaN(value) || math.IsInf(value,0) {
			return nil,fmt.Errorf("float literal out of range for f32")
		}
		out.Float=float32(value)
		out.Token=token.Token{Type:token.FLOAT,Literal:text,Span:expr.Span()}
	}
	ast.SetSpan(out,expr.Span())
	return out,nil
}

// Materialize is used only on successfully checked syntax. The original
// checked AST and source locations remain intact.
func Materialize(expr ast.Expression, typ *types.Type) ast.Expression {
	if fixed,err:=Fixed(expr,typ);err==nil && fixed!=nil {
		return fixed
	}
	if n,ok:=expr.(*ast.IntegerLiteral);ok && types.Equal(typ,types.F64) {
		tok:=n.Token
		tok.Type=token.FLOAT
		out:=&ast.FloatLiteral{Token:tok,Value:float64(n.Value)}
		ast.SetSpan(out,n.Span())
		return out
	}
	return nil
}
