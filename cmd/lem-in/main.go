package main

import (
	"bufio"
	"fmt"
	"os"

	"lem-in/internal/domain"
	"lem-in/internal/parser"
	"lem-in/internal/simulation"
	"lem-in/internal/solver"
)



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
	args := os.Args[1:]

	fileName, err := parser.GetFiles(args)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	graph, ants, err := parser.FillNest(fileName)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Validate graph and coordinates
	if err := parser.ValidateGraph(&graph, len(ants)); err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	if err := parser.ValidateCoordinates(&graph); err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Check connectivity
	if !parser.HasPath(&graph) {
		fmt.Println("ERROR: invalid data format")
		return
	}

	if len(ants) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	//printGraph(&graph)

	links := buildLinksMap(graph)

	paths := solver.GetBestPathSet(len(ants), graph.Start.Name, graph.End.Name, links)
	if len(paths) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Ensure no empty paths
	for _, p := range paths {
		if len(p) == 0 {
			fmt.Println("ERROR: invalid data format")
			return
		}
	}

	antDistribution := solver.DistributedAnts(len(ants), paths)

	simAnts := simulation.BuildAntsFromDistribution(
		antDistribution,
		graph.Rooms,
	)
	if len(simAnts) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	sim := simulation.NewSimulation(simAnts, graph.End)
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("ERROR: invalid data format")
	}
	fmt.Println()
	sim.Run()

	
}
