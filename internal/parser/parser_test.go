package parser

import (
	"os"
	"testing"
)

func TestFillNest(t *testing.T) {
	// Create a temporary test file
	content := `3
##start
0 2 0
1 7 0
2 13 0
3 18 0
##end
4 23 0
0-1
1-2
2-3
3-4
`
	tmp := "test_input.txt"
	os.WriteFile(tmp, []byte(content), 0o644)
	defer os.Remove(tmp)

	graph, ants, err := FillNest(tmp)
	if err != nil {
		t.Fatalf("FillNest failed: %v", err)
	}
	if graph.Start == nil || graph.End == nil {
		t.Fatalf("Start or End not set")
	}
	if len(ants) != 3 {
		t.Fatalf("Expected 3 ants, got %d", len(ants))
	}
}
