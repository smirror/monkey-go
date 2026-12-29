package cli

import "testing"

func TestCheckTypesHoleReport(t *testing.T) {
	path := writeProgram(t, `fn id<T>(x: T) -> T { ?body }`)
	assertCheckResult(t, []string{"check", "--types", path}, ExitFailure,
		path+":1:23", "type error: typed hole ?body: expected T; in scope:", "x: T")
}
