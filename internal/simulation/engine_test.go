package simulation

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"lem-in/internal/domain"
)

func TestSimulationRun(t *testing.T) {
	// Create rooms for a simple path: start -> mid -> end
	start := &domain.Room{Name: "start"}
	mid := &domain.Room{Name: "mid"}
	end := &domain.Room{Name: "end"}

	// Connect rooms
	start.Links = []*domain.Room{mid}
	mid.Links = []*domain.Room{end}
	end.Links = []*domain.Room{}

	// Paths for ants
	path := []*domain.Room{start, mid, end}

	// Create 2 ants
	ants := []*Ant{
		{ID: 1, Path: path, Position: 0},
		{ID: 2, Path: path, Position: 0},
	}

	// Capture printed output
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	sim := NewSimulation(ants, end)
	sim.Run()

	w.Close()
	out := new(bytes.Buffer)
	out.ReadFrom(r)
	os.Stdout = old

	output := out.String()

	// Check that both ants reached the end
	for _, ant := range ants {
		if ant.Position != len(ant.Path)-1 {
			t.Errorf("Ant %d did not reach end, position = %d", ant.ID, ant.Position)
		}
	}

	// Check that output contains expected moves in order
	expectedMoves := []string{
		"L1-mid",   // turn 1
		"L1-end L2-mid", // turn 2
		"L2-end",  // turn 3
	}

	for _, move := range expectedMoves {
		if !strings.Contains(output, move) {
			t.Errorf("Expected output to contain '%s', got:\n%s", move, output)
		}
	}
}

func TestCanLeaveStart(t *testing.T) {
	start := &domain.Room{Name: "start"}
	mid := &domain.Room{Name: "mid"}
	end := &domain.Room{Name: "end"}

	path := []*domain.Room{start, mid, end}

	ants := []*Ant{
		{ID: 1, Path: path, Position: 0},
		{ID: 2, Path: path, Position: 0},
	}

	sim := NewSimulation(ants, end)

	// The first ant can leave start
	if !sim.canLeaveStart(ants[0]) {
		t.Errorf("Ant 1 should be able to leave start")
	}

	// The second ant cannot leave while ant 1 is at start
	if sim.canLeaveStart(ants[1]) {
		t.Errorf("Ant 2 should not be able to leave start while ant 1 is at start")
	}

	// Move ant 1 to mid
	ants[0].Position = 1

	if !sim.canLeaveStart(ants[1]) {
		t.Errorf("Ant 2 should be able to leave now that ant 1 moved")
	}
}