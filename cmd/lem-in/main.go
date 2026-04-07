package main

import (
	"fmt"
	"os"

	"lem-in/internal/domain"
	"lem-in/internal/parser"
	"lem-in/internal/simulation"
	"lem-in/internal/solver"
)

func printGraph(g *domain.Graph) error {
	fmt.Println("Rooms:")
	for name, room := range g.Rooms {
		fmt.Printf("  %s (%d, %d)\n", name, room.X, room.Y)
	}

	fmt.Println("\nLinks:")
	for _, room := range g.Rooms {
		for _, neighbor := range room.Links {
			fmt.Printf("  %s -> %s\n", room.Name, neighbor.Name)
		}
	}

	if g.Start != nil {
		fmt.Println("\nStart:", g.Start.Name)
	}

	if g.End != nil {
		fmt.Println("End:", g.End.Name)
	}
	return nil
}

func buildLinksMap(g domain.Graph) map[string][]string {
	links := make(map[string][]string)
	for name, room := range g.Rooms {
		for _, neighbor := range room.Links {
			links[name] = append(links[name], neighbor.Name)
		}
	}
	return links
}

func main() {
	// g := domain.NewGraph()
	// g.AddRoom("A", 4,5)
	// g.AddRoom("B", 3,2)
	// g.AddRoom("C", 6,5)
	// g.AddRoom("D", 	fmt.Println(graph.End.Name)

	// g.AddLink("A", "B")
	// g.AddLink("B", "D")
	// g.AddLink("C", "B")
	// g.AddLink("A", "C")
	// g.SetStart("A")
	// path := solver.FindShortestPath(graph.Start.Name, graph.End.Name, buildLinksMap(graph), make(map[string]bool))
	// if path == nil {
	// 	fmt.Println("No path found")
	// } else {
	// 	fmt.Println("Shortest path:", path)
	// }
	// g.SetEnd("C")
	// printGraph(g)
	args := os.Args[1:] // skip program name

	fileName, err := parser.GetFiles(args)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("File:", fileName)
	// var ant domain.Ant
	graph, ant, err := parser.FillNest(fileName)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	 printGraph(&graph)

	// if graph.Start == nil || graph.End == nil {
	// 	fmt.Println("End room is nil:", graph.Start, graph.End)
	// }

	fmt.Println(len(ant))

	links := buildLinksMap(graph)

	paths := solver.GetBestPathSet(len(ant), graph.Start.Name, graph.End.Name, links)
	// if len(paths) == 0 {
	// 	fmt.Println("No paths found")
	// } else {
	// 	fmt.Println("Paths:")
	// 	for _, path := range paths {
	// 		fmt.Println(" ", path)
	// 	}
	// }
if len(ant) == 0 {
	fmt.Println("Error: invalid data format")
	return
}
	antDistribution := solver.DistributedAnts(len(ant), paths)
	simAnts := simulation.BuildAntsFromDistribution(
		antDistribution,
		graph.Rooms,
	)
	sim := simulation.NewSimulation(simAnts, graph.End)
	sim.Run()
	fmt.Println("Ant distribution:")
	for i, info := range antDistribution {
		fmt.Printf("Path %d: %v, Ants: %d\n", i+1, info.Steps, info.AntCount)
	}
}
