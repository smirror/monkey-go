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

type llvmModel struct {
	*encoder
	blocks  map[string][]string
	visited map[string]bool
	budget  int
}

var (
	checkedCall = regexp.MustCompile(`^call \{ i64, i1 \} @llvm\.(sadd|ssub|smul)\.with\.overflow\.i64\(i64 ([^, ]+), i64 ([^ )]+)\)$`)
	extract     = regexp.MustCompile(`^extractvalue \{ i64, i1 \} (%[\w.]+), ([01])$`)
	compare     = regexp.MustCompile(`^icmp (eq|ne|slt|sgt|sle|sge) i64 ([^, ]+), ([^ ]+)$`)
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
	m := llvmModel{e, map[string][]string{}, map[string]bool{}, 4096}
	block := ""
	for line := range strings.SplitSeq(body, "\n") {
		code, _, _ := strings.Cut(line, ";")
		switch code = strings.TrimSpace(code); {
		case code == "":
			continue
		case strings.HasSuffix(code, ":"):
			block = "%" + strings.TrimSuffix(code, ":")
		default:
			m.blocks[block] = append(m.blocks[block], code)
		}
	}
	value, err := m.run("%entry", "", map[string]string{"%arg0": "p0"})
	if err == nil && len(m.visited) != len(m.blocks) {
		return "", fmt.Errorf("unvisited LLVM block")
	}
	return value, err
}

func (m *llvmModel) run(label, from string, vars map[string]string) (string, error) {
	m.visited[label] = true
	lines := m.blocks[label]
	for i, line := range lines {
		m.budget--
		if m.budget < 0 {
			return "", fmt.Errorf("LLVM path budget exceeded")
		}
		if name, rhs, ok := strings.Cut(line, " = "); ok {
			value, err := m.assign(rhs, from, vars)
			if err != nil {
				return "", err
			}
			vars[name] = value
			continue
		}
		if i+1 == len(lines) {
			return m.exit(line, label, vars)
		}
		return faultResult(lines[i:])
	}
	return "", fmt.Errorf("missing LLVM terminator in %q", label)
}

func faultResult(lines []string) (string, error) {
	code := faultCall.FindStringSubmatch(lines[0])
	if code == nil || len(lines) != 2 || lines[1] != "unreachable" {
		return "", fmt.Errorf("unexpected LLVM operation %q", lines[0])
	}
	return app("fault", code[1]), nil
}

func (m *llvmModel) exit(line, label string, vars map[string]string) (string, error) {
	if target, ok := strings.CutPrefix(line, "br label "); ok {
		return m.run(target, label, vars)
	}
	if val, ok := strings.CutPrefix(line, "ret i64 "); ok {
		value, err := operand(vars, val)
		return app("ok", value), err
	}
	branch := conditional.FindStringSubmatch(line)
	if branch == nil {
		return "", fmt.Errorf("unsupported LLVM terminator %q", line)
	}
	cond, err := operand(vars, branch[1])
	if err != nil {
		return "", err
	}
	yes, err := m.run(branch[2], label, maps.Clone(vars))
	if err != nil {
		return "", err
	}
	no, err := m.run(branch[3], label, vars)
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

func (m *llvmModel) assign(rhs, from string, vars map[string]string) (string, error) {
	if parts := checkedCall.FindStringSubmatch(rhs); parts != nil {
		return m.operation(parts, vars)
	}
	if parts := compare.FindStringSubmatch(rhs); parts != nil {
		return m.operation(parts, vars)
	}
	if parts := extract.FindStringSubmatch(rhs); parts != nil {
		pair, err := operand(vars, parts[1])
		if err != nil {
			return "", err
		}
		if parts[2] == "1" {
			return app("overflow", pair), nil
		}
		return app("wrapped", pair), nil
	}
	if parts := widenBool.FindStringSubmatch(rhs); parts != nil {
		cond, err := operand(vars, parts[1])
		return app("ite", cond, "1", "0"), err
	}
	if strings.HasPrefix(rhs, "phi i64 ") {
		for _, arm := range incoming.FindAllStringSubmatch(rhs, -1) {
			if arm[2] == from {
				return operand(vars, arm[1])
			}
		}
	}
	return "", fmt.Errorf("unsupported LLVM operation %q from %q", rhs, from)
}

func (m *llvmModel) operation(parts []string, vars map[string]string) (string, error) {
	a, err := operand(vars, parts[2])
	if err != nil {
		return "", err
	}
	b, err := operand(vars, parts[3])
	if err != nil {
		return "", err
	}
	if op := map[string]string{"sadd": "+", "ssub": "-", "smul": "*"}[parts[1]]; op != "" {
		// Retain the unbounded sum/product until extractvalue selects a field.
		return m.define("Int", app(op, a, b)), nil
	}
	op := map[string]string{"eq": "=", "ne": "distinct", "slt": "<", "sgt": ">", "sle": "<=", "sge": ">="}[parts[1]]
	return m.define("Bool", app(op, a, b)), nil
}

func TestLLVMRejectsUnsupported(t *testing.T) {
	for _, body := range []string{
		"ret i64 poison",
		"ret i64 %missing",
		"%v = freeze i64 %arg0\nret i64 %v",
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
	loop := llvmModel{blocks: map[string][]string{"%a": {"br label %a"}}, visited: map[string]bool{}, budget: 2}
	if _, err := loop.run("%a", "", nil); err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatalf("expected path budget error, got %v", err)
	}
}
