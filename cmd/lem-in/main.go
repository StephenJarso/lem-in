package main

import ("fmt"
"os"
 "lem-in/internal/domain"
 "lem-in/internal/parser"
)
func printGraph(g *domain.Graph)error{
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
func main() {
	
	// g := domain.NewGraph()
	// g.AddRoom("A", 4,5)
	// g.AddRoom("B", 3,2)
	// g.AddRoom("C", 6,5)
	// g.AddRoom("D", 3,1)
	// g.AddLink("A", "B")
	// g.AddLink("B", "D")
	// g.AddLink("C", "B")
	// g.AddLink("A", "C")
	// g.SetStart("A")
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
	graph,ant,err:=parser.FillNest(fileName)
	fmt.Println(graph.End.Name)
	fmt.Println(len(ant))


}
