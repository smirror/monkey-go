package typecheck

import (
	"fmt"
	"monkey-go/src/types"
	"testing"
)

func TestEnumCoverageSharesRepeatedPayloadDomains(t *testing.T) {
	previous := types.Bool
	for i := 0; i < 30; i++ {
		layout, err := types.NewEnum(fmt.Sprintf("E%d", i), []types.Variant{
			{Name: "Left", Payload: []*types.Type{previous, previous}},
			{Name: "Right", Payload: []*types.Type{previous}},
		})
		if err != nil {
			t.Fatal(err)
		}
		previous = layout
	}
	builder := make(regionBuilder)
	regions := builder.regions(previous)
	if len(regions) != 2 || len(builder) != 31 {
		t.Fatalf("expected cached DAG of type domains, got %d regions, %d domains", len(regions), len(builder))
	}
}
