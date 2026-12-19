package verify

// This test reads one LLVM-validated, mem2reg-promoted function from jit.Lower.
// It deliberately has no default semantics for other LLVM instructions.
import (
	"fmt"
	"maps"
	"math/big"
	"regexp"
	"strings"
	"testing"
)

type llvmBlock []string

type llvmBranch struct {
	condition, yes, no string
}

type llvmBinary struct {
	opcode, left, right string
}

type llvmModel struct {
	*encoder
	blocks  map[string]llvmBlock
	visited map[string]bool
	budget  int
}

// Each edge carries the predecessor for phi and the SSA values on that path.
type llvmPath struct {
	label, from string
	vars        map[string]string
}

var (
	checkedCall = regexp.MustCompile(`^call \{ i64, i1 \} @llvm\.(sadd|ssub|smul)\.with\.overflow\.i64\(i64 ([^, ]+), i64 ([^ )]+)\)$`)
	extract     = regexp.MustCompile(`^extractvalue \{ i64, i1 \} (%[\w.]+), ([01])$`)
	compare     = regexp.MustCompile(`^icmp (eq|ne|slt|sgt|sle|sge) i64 ([^, ]+), ([^ ]+)$`)
	conjunction = regexp.MustCompile(`^(and) i1 ([^, ]+), ([^ ]+)$`)
	division    = regexp.MustCompile(`^sdiv i64 ([^, ]+), ([^ ]+)$`)
	widenBool   = regexp.MustCompile(`^zext i1 ([^ ]+) to i64$`)
	incoming    = regexp.MustCompile(`\[ ([^, ]+), (%[\w.]+) \]`)
	conditional = regexp.MustCompile(`^br i1 ([^, ]+), label (%[\w.]+), label (%[\w.]+)$`)
	faultCall   = regexp.MustCompile(`^call void @fault\(i32 (10[123]), i64 [0-9]+\)$`)
)

func (e *encoder) llvmOutcome(ir string) (string, error) {
	_, tail, ok := strings.Cut(ir, "define i64 @fn0(i64 %arg0) {\n")
	body, _, end := strings.Cut(tail, "\n}")
	if !ok || !end {
		return "", fmt.Errorf("expected unary i64 @fn0")
	}
	m := llvmModel{e, readBlocks(strings.Split(body, "\n")), map[string]bool{}, 4096}
	value, err := m.run(llvmPath{label: "%entry", vars: map[string]string{"%arg0": "p0"}})
	if err == nil && len(m.visited) != len(m.blocks) {
		return "", fmt.Errorf("unvisited LLVM block")
	}
	return value, err
}

func readBlocks(lines []string) map[string]llvmBlock {
	blocks := map[string]llvmBlock{}
	block := ""
	for _, line := range lines {
		code, _, _ := strings.Cut(line, ";")
		switch code = strings.TrimSpace(code); {
		case code == "":
			continue
		case strings.HasSuffix(code, ":"):
			block = "%" + strings.TrimSuffix(code, ":")
		default:
			blocks[block] = append(blocks[block], code)
		}
	}
	return blocks
}

func (m *llvmModel) run(path llvmPath) (string, error) {
	m.visited[path.label] = true
	lines := m.blocks[path.label]
	for i, line := range lines {
		m.budget--
		if m.budget < 0 {
			return "", fmt.Errorf("LLVM path budget exceeded")
		}
		name, rhs, ok := strings.Cut(line, " = ")
		if !ok {
			return m.exit(lines[i:], path)
		}
		if div := division.FindStringSubmatch(rhs); div != nil {
			return m.divide(path, name, div, lines[i+1:])
		}
		value, err := m.assign(rhs, path)
		if err != nil {
			return "", err
		}
		path.vars[name] = value
	}
	return "", fmt.Errorf("missing LLVM terminator in %q", path.label)
}

// The lowerer emits sdiv last in a guarded block. If a guard is lost,
// reaching an invalid division is a mismatch, even if its result is unused.
func (m *llvmModel) divide(path llvmPath, name string, div []string, rest llvmBlock) (string, error) {
	if len(rest) == 0 {
		return "", fmt.Errorf("missing terminator after sdiv")
	}
	a, err := operand(path.vars, div[1])
	if err != nil {
		return "", err
	}
	b, err := operand(path.vars, div[2])
	if err != nil {
		return "", err
	}
	path.vars[name] = m.quotient(a, b)
	next, err := m.exit(rest, path)
	if err != nil {
		return "", err
	}
	minByMinusOne := all(app("=", a, "(- 9223372036854775808)"), app("=", b, "(- 1)"))
	invalid := app("or", app("=", b, "0"), minByMinusOne)
	return app("ite", invalid, "invalid", next), nil
}

func (lines llvmBlock) faultResult() (string, error) {
	if len(lines) != 2 || lines[1] != "unreachable" {
		return "", fmt.Errorf("unexpected LLVM operation %q", lines[0])
	}
	code := faultCall.FindStringSubmatch(lines[0])
	if code == nil {
		return "", fmt.Errorf("unknown LLVM fault %q", lines[0])
	}
	return app("fault", code[1]), nil
}

func (m *llvmModel) exit(lines llvmBlock, path llvmPath) (string, error) {
	if len(lines) > 1 {
		return lines.faultResult()
	}
	line := lines[0]
	if target, ok := strings.CutPrefix(line, "br label "); ok {
		return m.run(llvmPath{target, path.label, path.vars})
	}
	if val, ok := strings.CutPrefix(line, "ret i64 "); ok {
		value, err := operand(path.vars, val)
		return app("ok", value), err
	}
	branch := conditional.FindStringSubmatch(line)
	if branch == nil {
		return "", fmt.Errorf("unsupported LLVM terminator %q", line)
	}
	return m.branch(llvmBranch{branch[1], branch[2], branch[3]}, path)
}

func (m *llvmModel) branch(br llvmBranch, path llvmPath) (string, error) {
	cond, err := operand(path.vars, br.condition)
	if err != nil {
		return "", err
	}
	yes, err := m.run(llvmPath{br.yes, path.label, maps.Clone(path.vars)})
	if err != nil {
		return "", err
	}
	no, err := m.run(llvmPath{br.no, path.label, path.vars})
	if err != nil {
		return "", err
	}
	return app("ite", cond, yes, no), nil
}

func operand(vars map[string]string, text string) (string, error) {
	if value, ok := vars[text]; ok {
		return value, nil
	}
	if text == "true" || text == "false" {
		return text, nil
	}
	if n, ok := new(big.Int).SetString(text, 10); ok && n.IsInt64() {
		return numeral(n), nil
	}
	return "", fmt.Errorf("unsupported LLVM operand %q", text)
}

func (m *llvmModel) assign(rhs string, path llvmPath) (string, error) {
	for _, pattern := range []*regexp.Regexp{checkedCall, compare, conjunction} {
		if parts := pattern.FindStringSubmatch(rhs); parts != nil {
			return m.operation(llvmBinary{parts[1], parts[2], parts[3]}, path.vars)
		}
	}
	if parts := extract.FindStringSubmatch(rhs); parts != nil {
		return overflowField(parts, path.vars)
	}
	if parts := widenBool.FindStringSubmatch(rhs); parts != nil {
		cond, err := operand(path.vars, parts[1])
		return app("ite", cond, "1", "0"), err
	}
	if strings.HasPrefix(rhs, "phi i64 ") {
		return path.phi(incoming.FindAllStringSubmatch(rhs, -1))
	}
	return "", fmt.Errorf("unsupported LLVM operation %q from %q", rhs, path.from)
}

func overflowField(parts []string, vars map[string]string) (string, error) {
	pair, err := operand(vars, parts[1])
	if parts[2] == "1" {
		return app("overflow", pair), err
	}
	return app("wrapped", pair), err
}

func (path llvmPath) phi(arms [][]string) (string, error) {
	for _, arm := range arms {
		if arm[2] == path.from {
			return operand(path.vars, arm[1])
		}
	}
	return "", fmt.Errorf("missing phi arm from %q", path.from)
}

func (m *llvmModel) operation(inst llvmBinary, vars map[string]string) (string, error) {
	a, err := operand(vars, inst.left)
	if err != nil {
		return "", err
	}
	b, err := operand(vars, inst.right)
	if err != nil {
		return "", err
	}
	if op := map[string]string{"sadd": "+", "ssub": "-", "smul": "*"}[inst.opcode]; op != "" {
		// Retain the unbounded sum/product until extractvalue selects a field.
		return m.define("Int", app(op, a, b)), nil
	}
	op := map[string]string{"and": "and", "eq": "=", "ne": "distinct", "slt": "<", "sgt": ">", "sle": "<=", "sge": ">="}[inst.opcode]
	return m.define("Bool", app(op, a, b)), nil
}

func TestLLVMRejectsUnsupported(t *testing.T) {
	for _, body := range []string{
		"ret i64 poison",
		"ret i64 %missing",
		"%v = freeze i64 %arg0\nret i64 %v",
		"%v = sdiv exact i64 %arg0, 2\nret i64 %v",
		"%v = sdiv i64 %arg0, 2",
		"call void @fault(i32 100, i64 0)\nunreachable",
		"call void @fault(i32 101, i64 0)\nret i64 0",
		"br label %missing",
		"ret i64 0\nextra:\nret i64 0",
		"br i1 false, label %bad, label %ok\nbad:\nunreachable\nok:\nret i64 0",
		"br label %join\njoin:\n%v = phi i64 [ 1, %other ]\nret i64 %v",
	} {
		ir := "define i64 @fn0(i64 %arg0) {\nentry:\n" + body + "\n}"
		if _, err := new(encoder).llvmOutcome(ir); err == nil {
			t.Errorf("accepted %s", ir)
		}
	}
	loop := llvmModel{blocks: map[string]llvmBlock{"%a": {"br label %a"}}, visited: map[string]bool{}, budget: 2}
	if _, err := loop.run(llvmPath{label: "%a"}); err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatalf("expected path budget error, got %v", err)
	}
}
