package jit

import (
	"fmt"
	"math"
	"math/rand"
	"monkey-go/src/conformance"
	"strconv"
)

const generatorVersion = "scalar-v1"
const searchDepth = 4

// Two #560 mutations share the increment witness.
func fixedSources() []string {
	inputs := map[string]int64{
		"increment": math.MaxInt64, "discard": math.MaxInt64, "skip": math.MaxInt64,
		"rare": 31415926, "leftFailure": math.MaxInt64, "guardedDivision": 0,
	}
	var sources []string
	for _, c := range conformance.ScalarCases() {
		if x, ok := inputs[c.Name]; ok {
			sources = append(sources, c.Source(x))
		}
	}
	return sources
}

type generator struct{ *rand.Rand }

func (g generator) input() int64 {
	if g.Intn(4) == 0 {
		return int64(g.Uint64())
	}
	xs := conformance.ScalarInputs()
	return xs[g.Intn(len(xs))]
}

// Internal nodes carry an operator; leaves carry a literal or x.
type generatedExpr struct {
	op   string
	args []generatedExpr
}

func (e generatedExpr) String() string {
	switch len(e.args) {
	case 0:
		return e.op
	case 1:
		return "(-(" + e.args[0].String() + "))"
	case 2:
		return fmt.Sprintf("(%s %s %s)", e.args[0], e.op, e.args[1])
	default:
		return fmt.Sprintf("(if %s { %s } else { %s })", e.args[0], e.args[1], e.args[2])
	}
}

// Generate by result sort. The root stays i64 to share ScalarCase's ABI.
func (g generator) integer(depth int) generatedExpr {
	if depth == 0 || g.Intn(5) == 0 {
		if g.Intn(2) == 0 {
			return generatedExpr{op: "x"}
		}
		return generatedExpr{op: strconv.FormatInt(g.input(), 10)}
	}
	d := depth - 1
	switch g.Intn(8) {
	case 0, 1:
		return generatedExpr{"if", []generatedExpr{g.boolean(d), g.integer(d), g.integer(d)}}
	case 2:
		return generatedExpr{"-", []generatedExpr{g.integer(d)}}
	default:
		return g.binary(d, g.integer, "+", "-", "*", "/", "%")
	}
}

func (g generator) boolean(depth int) generatedExpr {
	if depth == 0 {
		return generatedExpr{op: strconv.FormatBool(g.Intn(2) == 0)}
	}
	if g.Intn(2) == 0 {
		return g.binary(depth-1, g.boolean, "&&", "||")
	}
	return g.binary(depth-1, g.integer, "<", ">", "<=", ">=", "==", "!=")
}

func (g generator) binary(depth int, child func(int) generatedExpr, ops ...string) generatedExpr {
	left := child(depth)
	return generatedExpr{ops[g.Intn(len(ops))], []generatedExpr{left, child(depth)}}
}

func (g generator) source() string {
	return conformance.ScalarCase{Body: g.integer(searchDepth).String()}.Source(g.input())
}
