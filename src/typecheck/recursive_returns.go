package typecheck

import (
	"slices"
	"strings"

	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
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
	decl      *ast.LetStatement
	fn        *ast.FunctionLiteral
	shape     functionShape
	body      *types.Type // complete equation for structural growth checks
	reachable *types.Type // only reachable exits contribute to the solution
	canReturn bool
}

func (c *checker) recursiveFunctions(group []recursiveFunction) *types.Type {
	uses := &returnUses{outer: c.returnUses, variables: make(map[types.ID]bool)}
	for _, f := range group {
		c.bind(f.decl.Name, functionType(f.shape.params, f.shape.result))
		if !f.shape.explicitResult {
			uses.variables[f.shape.result.ID()] = true
		}
	}
	c.returnUses = uses
	// Collect symbolic return equations once per reconciliation pass. Never
	// publish provisional signatures, diagnostics or specializations.
	for i := range group {
		f := &group[i]
		if !f.shape.explicitResult {
			f.body = c.bodyResult(f.fn, f.shape)
		}
	}
	c.returnUses = uses.outer
	// A bad local declaration need not invalidate an independent return
	// equation. Only suppress constraints that depend on a failed result.
	divergent := c.markReturnPaths(group)
	failed, growing := c.solveReturns(group)
	// Preserve the original structural rejection: replacing a call by Never
	// must not erase the constructor cycle that made this group ill typed.
	if !growing && len(divergent) != 0 {
		if c.exitHints.found == nil {
			c.exitHints.found = make(map[ast.Expression]bool)
		}
		for _, expr := range divergent {
			c.exitHints.found[expr] = true
		}
	}
	// A failed equation has no operand type to resolve. Do not turn the
	// same growth error into an ambiguous overload at each dependent use.
	if len(failed) != 0 {
		c.pendingOperators = slices.DeleteFunc(c.pendingOperators, func(p pendingOperator) bool {
			return dependsOnVariables(p.left, failed) || dependsOnVariables(p.right, failed)
		})
	}
	c.checkReturnUses(uses.pending, failed)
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
func (c *checker) solveReturns(group []recursiveFunction) (map[types.ID]bool, bool) {
	vars := make(map[types.ID]int)
	for i, f := range group {
		if t := c.solver.Resolve(f.shape.result); !f.shape.explicitResult && t.Kind() == types.Variable {
			vars[t.ID()] = i
		}
	}
	edges := make([][]int, len(group))
	var nested map[int][]int
	for i, f := range group {
		if f.body == nil {
			continue
		}
		for _, term := range returnTerms(c.solver.Resolve(f.body)) {
			if j, ok := vars[term.ID()]; ok {
				edges[i] = append(edges[i], j)
				continue
			}
			for id := range types.FreeVariables(term) {
				if j, ok := vars[id]; ok {
					edges[i] = append(edges[i], j)
					if nested == nil {
						nested = make(map[int][]int)
					}
					nested[i] = append(nested[i], j)
				}
			}
		}
		slices.Sort(edges[i])
	}
	failed := make(map[types.ID]bool)
	if len(nested) != 0 {
		c.checkReturnGrowth(group, edges, nested, failed)
	}
	growing := len(failed) != 0
	// Reachability can remove individual alternatives even in a function
	// that returns normally. Rebuild affected edges before SCC reduction.
	for i, f := range group {
		if f.body == nil || types.Equal(f.body, f.reachable) {
			continue
		}
		group[i].body = f.reachable
		edges[i] = nil
		for id := range types.FreeVariables(c.solver.Resolve(f.reachable)) {
			if j, ok := vars[id]; ok {
				edges[i] = append(edges[i], j)
			}
		}
		slices.Sort(edges[i])
	}
	components(edges, func(indices []int) {
		if group[indices[0]].shape.explicitResult {
			return
		}
		valid := true
		for _, i := range indices {
			if failed[group[i].shape.result.ID()] || group[i].body == nil || dependsOnVariables(group[i].body, failed) {
				valid = false
			}
		}
		if valid && c.reduceReturns(group, indices) {
			return
		}
		for _, i := range indices {
			failed[group[i].shape.result.ID()] = true
		}
	})
	return failed, growing
}

func returnTerms(body *types.Type) []*types.Type {
	if body.Kind() == types.Union {
		return body.Arguments()
	}
	return []*types.Type{body}
}

// An edge under a constructor is invalid exactly when it belongs to a
// cycle. Check the original equations, including unreachable code, before
// replacing non-returning bodies with Never. Report once per growing SCC.
func (c *checker) checkReturnGrowth(group []recursiveFunction, edges [][]int, nested map[int][]int, failed map[types.ID]bool) {
	component := make([]int, len(group))
	components(edges, func(indices []int) {
		label := indices[0] + 1
		for _, i := range indices {
			component[i] = label
		}
		for _, i := range indices {
			for _, j := range nested[i] {
				if component[j] != label {
					continue
				}
				name := group[i].decl.Name
				c.errorAt(name.Span(), "incompatible inferred return type: growing recursive type in %s; declare a recursive enum or struct and annotate the return", name.Value)
				for _, k := range indices {
					failed[group[k].shape.result.ID()] = true
				}
				return
			}
		}
	})
}

func dependsOnVariables(t *types.Type, variables map[types.ID]bool) bool {
	if len(variables) == 0 || t == nil {
		return false
	}
	if t.Kind() == types.Variable {
		return variables[t.ID()]
	}
	for id := range types.FreeVariables(t) {
		if variables[id] {
			return true
		}
	}
	return false
}

// Bound expansion across a chain of otherwise finite equations, e.g. each
// result duplicating the next one in a tuple. Never publish a truncated type.
const maxRecursiveReturnBytes = 64 << 10

func (c *checker) reduceReturns(group []recursiveFunction, indices []int) bool {
	cycle := make(map[types.ID]bool)
	for _, i := range indices {
		if t := c.solver.Resolve(group[i].shape.result); t.Kind() == types.Variable {
			cycle[t.ID()] = true
		}
	}
	terms := []*types.Type{types.NeverType}
	for _, i := range indices {
		for _, term := range returnTerms(c.solver.Resolve(group[i].body)) {
			if !cycle[term.ID()] {
				terms = append(terms, term)
			}
		}
	}
	result, _ := types.Join(terms...)
	if len(result.ID()) > maxRecursiveReturnBytes {
		name := group[indices[0]].decl.Name
		c.errorAt(name.Span(), "recursive return type too large for %s; add a return annotation", name.Value)
		return false
	}
	for _, i := range indices {
		f := group[i]
		if err := c.solver.Unify(f.shape.result, result); err != nil {
			c.errorAt(f.decl.Name.Span(), "incompatible inferred return type for %s", f.decl.Name.Value)
			return false
		}
	}
	return true
}

// A use requires assignability, not equality with the result. In particular
// f(f(n)) does not provide a base case, and assigning f(n) to a captured
// cell must not erase that cell's independent contribution to the result.
// Nested groups may refer to still-open results of enclosing functions.
type returnUses struct {
	outer     *returnUses
	variables map[types.ID]bool
	fresh     map[types.ID]bool
	pending   []returnUse
}

type returnUse struct {
	from, to *types.Type
	span     token.Span
}

// Only an identical constraint at the same site can be a duplicate. A
// nested argument and its parent can independently violate the same type.
func (c *checker) checkReturnUses(uses []returnUse, unresolved map[types.ID]bool) {
	type site struct {
		span     token.Span
		from, to types.ID
	}
	var failed map[site]bool
	for _, use := range uses {
		if dependsOnVariables(use.from, unresolved) || dependsOnVariables(use.to, unresolved) {
			continue
		}
		key := site{use.span, c.solver.Resolve(use.from).ID(), c.solver.Resolve(use.to).ID()}
		if failed[key] {
			continue
		}
		if !c.require(use.from, use.to, use.span) {
			if failed == nil {
				failed = make(map[site]bool)
			}
			failed[key] = true
		}
	}
}

func (uses *returnUses) trackInstantiation(replacements map[types.ID]*types.Type) {
	if uses.fresh == nil {
		uses.fresh = make(map[types.ID]bool)
	}
	for _, variable := range replacements {
		uses.fresh[variable.ID()] = true
	}
}

func (c *checker) deferReturnUse(from, to *types.Type, span token.Span) bool {
	if types.Equal(from, to) {
		return false
	}
	for _, t := range []*types.Type{from, to} {
		if types.Concrete(t) {
			continue
		}
		for id := range types.FreeVariables(c.solver.Resolve(t)) {
			for scope := c.returnUses; scope != nil; scope = scope.outer {
				if scope.variables[id] {
					// An unbound specialization variable belongs to this call,
					// unlike a declared parameter or captured cell. Bind it TO
					// the symbolic argument so id(f()) still returns R, without
					// fixing R to the type of a use site such as f(f(n)).
					input := c.solver.Resolve(to)
					if c.returnUses.fresh[input.ID()] && c.solver.Unify(input, from) == nil {
						return true
					}
					// Replay at the innermost boundary first. If the use still
					// depends on an outer result, require will defer it again.
					c.returnUses.pending = append(c.returnUses.pending, returnUse{from, to, span})
					return true
				}
			}
		}
	}
	return false
}
