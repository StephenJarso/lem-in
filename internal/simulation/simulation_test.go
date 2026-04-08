package simulation
import (
    "testing"
    "lem-in/internal/domain"
)

func TestSimulation_Run(t *testing.T) {
    start := &domain.Room{Name: "S"}
    end := &domain.Room{Name: "E"}
    path := []*domain.Room{start, &domain.Room{Name: "A"}, end}

    ants := []*Ant{
        {ID: 1, Path: path},
        {ID: 2, Path: path},
    }

    sim := NewSimulation(ants, end)
    // This should run without panic and all ants should reach the end
    sim.Run()

    for _, ant := range ants {
        if ant.Path[len(ant.Path)-1].Name != "E" {
            t.Errorf("Ant %d did not reach the end", ant.ID)
        }
    }
}