package builtin

import (
	"monkey-go/src/object"
	"regexp"
	"regexp/syntax"
)

const (
	maxRegexBytes  = 2048
	maxRegexGroups = 16
	maxRegexSize   = 2048
	maxRegexWork   = 32 << 20
)

// Count repetitions before Compile expands them. Stop growing at the first
// over-budget subtree so nested repetitions cannot overflow the estimate.
func regexSize(r *syntax.Regexp) int {
	size := 1
	if r.Op == syntax.OpLiteral {
		size += len(r.Rune)
	}
	for _, child := range r.Sub {
		size += regexSize(child)
		if size > maxRegexSize {
			return size
		}
	}
	if r.Op == syntax.OpRepeat {
		size *= max(1, r.Max, r.Min+1)
	}
	return size
}

func compileRegex(pattern string, bytes int) (*regexp.Regexp, object.Object) {
	if len(pattern) > maxRegexBytes {
		return nil, dataError("too_large")
	}
	tree, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil, dataError("invalid_regex")
	}
	if tree.MaxCap() > maxRegexGroups {
		return nil, dataError("too_complex")
	}
	if regexSize(tree) > min(maxRegexSize, maxRegexWork/(bytes+1)) {
		return nil, dataError("too_complex")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, dataError("invalid_regex")
	}
	return re, nil
}

func regexInputs(args []object.Object) (*regexp.Regexp, string, object.Object) {
	pattern, failure := inputText(args[0])
	if failure != nil {
		return nil, "", failure
	}
	text, failure := inputText(args[1])
	if failure != nil {
		return nil, "", failure
	}
	re, failure := compileRegex(pattern, len(text))
	return re, text, failure
}

func regexIsMatch(args ...object.Object) object.Object {
	re, text, failure := regexInputs(args)
	if failure != nil {
		return failure
	}
	return Ok(&object.Boolean{Value: re.MatchString(text)})
}

func regexCaptures(args ...object.Object) object.Object {
	re, text, failure := regexInputs(args)
	if failure != nil {
		return failure
	}
	indices := re.FindStringSubmatchIndex(text)
	if indices == nil {
		return Ok(None())
	}
	groups := make([]object.Object, len(indices)/2)
	for i := range groups {
		start, end := indices[2*i], indices[2*i+1]
		if start < 0 {
			groups[i] = None()
		} else {
			groups[i] = Some(&object.String{Value: text[start:end]})
		}
	}
	return Ok(Some(&object.Array{Elements: groups}))
}

func regexReplaceFirst(args ...object.Object) object.Object {
	re, text, failure := regexInputs(args)
	if failure != nil {
		return failure
	}
	replacement, failure := inputText(args[2])
	if failure != nil {
		return failure
	}
	pos := re.FindStringIndex(text)
	if pos == nil {
		return Ok(args[1])
	}
	if len(text)-(pos[1]-pos[0])+len(replacement) > maxDataBytes {
		return dataError("too_large")
	}
	return Ok(&object.String{Value: text[:pos[0]] + replacement + text[pos[1]:]})
}
