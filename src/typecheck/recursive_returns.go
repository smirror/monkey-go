package typecheck

import (
	"slices"
	"strings"

	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Captures include references through nested closures and exclude shadowed
// spellings. Check non-cyclic declarations normally, including generalization.
func (c *checker) functionGroup(nodes []ast.Statement, ret *returns) *types.Type {
	a := c.result.Analysis
	positions := make(map[semantic.BindingID]int, len(nodes))
	for i, node := range nodes {
		positions[c.binding(node.(*ast.LetStatement).Name)] = i
	}
	edges := make([][]int, len(nodes))
	for i, node := range nodes {
		fn := node.(*ast.LetStatement).Value.(*ast.FunctionLiteral)
		for id := range a.Frames[a.Functions[fn]].Captures {
			if j, ok := positions[id]; ok {
				edges[i] = append(edges[i], j)
			}
		}
		slices.Sort(edges[i])
	}
	components(edges, func(group []int) {
		if len(group) == 1 {
			c.statementExpected(nodes[group[0]], nil, ret)
			return
		}
		members := make([]recursiveFunction, len(group))
		for i, index := range group {
			n := nodes[index].(*ast.LetStatement)
			fn := n.Value.(*ast.FunctionLiteral)
			members[i] = recursiveFunction{decl: n, fn: fn, shape: c.shape(fn, nil)}
		}
		// Keep contextual constraints independent of declaration order.
		slices.SortFunc(members, func(a, b recursiveFunction) int {
			return strings.Compare(a.decl.Name.Value, b.decl.Name.Value)
		})
		c.recursiveFunctions(members)
	})
	return c.nodes[nodes[len(nodes)-1]]
}

type recursiveFunction struct {
	decl  *ast.LetStatement
	fn    *ast.FunctionLiteral
	shape functionShape
	body  *types.Type
}

func (c *checker) recursiveFunctions(group []recursiveFunction) *types.Type {
	for _, f := range group {
		c.bind(f.decl.Name, functionType(f.shape.params, f.shape.result))
	}
	// Collect symbolic return equations once. Do not rerun the checker or
	// publish speculative Never signatures, diagnostics or specializations.
	before := len(c.result.Diagnostics)
	for i := range group {
		f := &group[i]
		if !f.shape.explicitResult {
			f.body = c.bodyResult(f.fn, f.shape)
		}
	}
	if len(c.result.Diagnostics) == before {
		c.solveReturns(group)
	}
	for _, f := range group {
		if f.shape.explicitResult {
			c.functionBody(f.fn, f.shape)
		}
	}
	c.solveOperators()
	for _, f := range group {
		typ := c.solver.Resolve(functionType(f.shape.params, f.shape.result))
		if len(group) == 1 {
			typ = c.generalize(f.fn, c.binding(f.decl.Name), typ)
		}
		c.bind(f.decl.Name, typ)
		c.result.functionTemplates[f.fn] = typ
		c.note(f.fn, typ)
		c.note(f.decl, typ)
	}
	return c.nodes[group[0].decl]
}

// A call dependency need not be a result dependency (e.g. g(); 1).
// Collapse only cycles in the actual return equations. Within a component
// of union edges every member reaches every other, so their least solution
// is the join of all non-cycle terms, starting with Never. This takes one
// reduction per component rather than repeated substitution of growing types.
func (c *checker) solveReturns(group []recursiveFunction) {
	vars := make(map[types.ID]int)
	for i, f := range group {
		if t := c.solver.Resolve(f.shape.result); !f.shape.explicitResult && t.Kind() == types.Variable {
			vars[t.ID()] = i
		}
	}
	edges := make([][]int, len(group))
	for i, f := range group {
		if f.body == nil {
			continue
		}
		for id := range types.FreeVariables(c.solver.Resolve(f.body)) {
			if j, ok := vars[id]; ok {
				edges[i] = append(edges[i], j)
			}
		}
		slices.Sort(edges[i])
	}
	before := len(c.result.Diagnostics)
	components(edges, func(indices []int) {
		if group[indices[0]].body != nil && len(c.result.Diagnostics) == before {
			c.reduceReturns(group, indices)
		}
	})
}

// Bound expansion across a chain of otherwise finite equations, e.g. each
// result duplicating the next one in a tuple. Never publish a truncated type.
const maxRecursiveReturnBytes = 64 << 10

func (c *checker) reduceReturns(group []recursiveFunction, indices []int) {
	cycle := make(map[types.ID]bool)
	for _, i := range indices {
		if t := c.solver.Resolve(group[i].shape.result); t.Kind() == types.Variable {
			cycle[t.ID()] = true
		}
	}
	terms := []*types.Type{types.NeverType}
	for _, i := range indices {
		f := group[i]
		body := c.solver.Resolve(f.body)
		members := []*types.Type{body}
		if body.Kind() == types.Union {
			members = body.Arguments()
		}
		for _, term := range members {
			if cycle[term.ID()] {
				continue
			}
			for id := range types.FreeVariables(term) {
				if cycle[id] {
					c.errorAt(f.decl.Name.Span(), "incompatible inferred return type: growing recursive type in %s; declare a recursive enum or struct and annotate the return", f.decl.Name.Value)
					return
				}
			}
			terms = append(terms, term)
		}
	}
	result, _ := types.Join(terms...)
	if result.Kind() == types.Never {
		// Passing a recursive result as an argument may already have unified
		// its variable with an input. R = R then constrains that input, not
		// just a closed cycle: leave it open for the caller to instantiate.
		if input := c.recursiveInput(group, cycle); input != nil {
			result = input
		}
	}
	if len(result.ID()) > maxRecursiveReturnBytes {
		name := group[indices[0]].decl.Name
		c.errorAt(name.Span(), "recursive return type too large for %s; add a return annotation", name.Value)
		return
	}
	for _, i := range indices {
		f := group[i]
		if err := c.solver.Unify(f.shape.result, result); err != nil {
			c.errorAt(f.decl.Name.Span(), "incompatible inferred return type for %s", f.decl.Name.Value)
			return
		}
	}
}

func (c *checker) recursiveInput(group []recursiveFunction, cycle map[types.ID]bool) *types.Type {
	for _, f := range group {
		for _, param := range f.shape.params {
			for id, input := range types.FreeVariables(c.solver.Resolve(param.Type)) {
				if cycle[id] {
					return input
				}
			}
		}
	}
	return nil
}
