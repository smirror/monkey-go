package ast

import "strings"

func tuplePatternString(elements []*Pattern) string {
	items := make([]string, len(elements))
	for i, pattern := range elements {
		items[i] = pattern.String()
	}
	body := strings.Join(items, ", ")
	if len(items) == 1 {
		body += ","
	}
	return "(" + body + ")"
}

func tuplePatternBinders(elements []*Pattern) []*Identifier {
	var binders []*Identifier
	for _, element := range elements {
		binders = append(binders, element.Binders()...)
	}
	return binders
}

// DuplicateBinder returns the first repeated lexical symbol, including
// nested patterns. Hygiene identities distinguish different origins.
func (p *Pattern) DuplicateBinder() *Identifier {
	seen := make(map[Symbol]bool)
	for _, binder := range p.Binders() {
		symbol := binder.Symbol()
		if seen[symbol] {
			return binder
		}
		seen[symbol] = true
	}
	return nil
}
