package main

import(
	"lem-in/internal/domain"
	"lem-in/internal/simulation"

)

func main() {
a := &domain.Room{Name: "S"}
	b := &domain.Room{Name: "E"}

	// Example paths
	path1 := []*domain.Room{a, &domain.Room{Name: "A"}, &domain.Room{Name: "B"}, b}
	path2 := []*domain.Room{a, &domain.Room{Name: "C"}, b}

	ants := []*simulation.Ant{
		{ID: 1, Path: path1},
		{ID: 2, Path: path2},
		{ID: 3, Path: path1},
	}

	sim := simulation.NewSimulation(ants, b)
	sim.Run()
}
