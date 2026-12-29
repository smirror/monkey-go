package compiler_test

import "testing"

func TestStringLiteralParity(t *testing.T) {
	assertDestructureParity(t, "let s=`{\"name\":\"言語\"}`; (s,`^\\p{Han}+$`, `a\nb`.len())")
	assertDestructureParity(t, `("\xC3\xA9"=="\u{e9}","\x00\xff".len(),f"\u{7b}{42}\x7D")`)
	assertDestructureParity(t, "f\"{ `}` }\"")
}
