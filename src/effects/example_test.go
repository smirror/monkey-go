package effects_test

import (
	"fmt"
	"monkey-go/src/effects"
	"monkey-go/src/engine"
)

func ExampleAnalyze() {
	const entry = "main.mk"
	session := engine.NewTypeSession()
	checked := session.Analyze(entry, `
		fn load(){read_file("config");42}
		fn answer(){load()}`)
	report, err := effects.Analyze(entry, checked, session.CheckedModules())
	if err != nil {
		panic(err)
	}
	summary, ok := report[effects.ID{Module: entry, Name: "answer"}]
	if !ok || len(summary[effects.Unknown]) != 0 {
		panic("incomplete summary")
	}
	for _, step := range summary[effects.FileRead] {
		fmt.Println(step.Owner.Name, step.Operation, step.Span.Start.Line)
	}
	// Output:
	// answer call 3
	// load read_file 2
}
