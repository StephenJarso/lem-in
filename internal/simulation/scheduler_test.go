package simulation

import (
	"reflect"
	"testing"

	"lem-in/internal/domain"
	"lem-in/internal/solver"
)

func TestBuildAntsFromDistribution(t *testing.T) {
	// Setup rooms
	rooms := map[string]*domain.Room{
		"A": {Name: "A"},
		"B": {Name: "B"},
		"C": {Name: "C"},
		"D": {Name: "D"},
	}

	// Setup paths distribution
	distribution := []solver.PathInfo{
		{Steps: []string{"A", "B", "C"}, AntCount: 2},
		{Steps: []string{"A", "D", "C"}, AntCount: 1},
	}

	ants := BuildAntsFromDistribution(distribution, rooms)

	// Check total number of ants
	expectedTotal := 3
	if len(ants) != expectedTotal {
		t.Fatalf("Expected %d ants, got %d", expectedTotal, len(ants))
	}

	// Check round-robin assignment order
	expectedPaths := [][]string{
		{"A", "B", "C"}, // Ant 1
		{"A", "D", "C"}, // Ant 2
		{"A", "B", "C"}, // Ant 3
	}

	for i, ant := range ants {
		var antPath []string
		for _, room := range ant.Path {
			antPath = append(antPath, room.Name)
		}

		if !reflect.DeepEqual(antPath, expectedPaths[i]) {
			t.Errorf("Ant %d path mismatch. Got %v, expected %v", ant.ID, antPath, expectedPaths[i])
		}

		if ant.ID != i+1 {
			t.Errorf("Ant ID mismatch. Got %d, expected %d", ant.ID, i+1)
		}
	}

	// No need to check original distribution; BuildAntsFromDistribution does not modify it
}