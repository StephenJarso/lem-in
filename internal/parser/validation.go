package parser

import (
	"fmt"
	"lem-in/internal/domain"
)

//validate graph
func ValidateGraph(g *domain.Graph, ants int) error {
	if ants <= 0 {
		return fmt.Errorf("Error: Invalid number of ants")
	}

	if g.Start == nil {
		return fmt.Errorf("Error: No start room")
	}

	if g.End == nil {
		return fmt.Errorf("Error: No end room")
	}

	if len(g.Rooms) == 0 {
		return fmt.Errorf("Error: No rooms")
	}
return nil
}

//ensure no duplicates 
func ValidateCoordinates(g *domain.Graph) error {
	pos := make(map[string]bool)

	for _, r := range g.Rooms {
	    key := fmt.Sprintf("%d,%d", r.X, r.Y)

		if pos[key] {
			return fmt.Errorf("Error: Duplicate coordinates")
		}
		pos[key] = true
	}
	return nil
}

//validate connectivity 
func HasPath(g *domain.Graph) bool {
	visited := make(map[*domain.Room]bool) 
	queue := []*domain.Room{g.Start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == g.End {
          return true
		}

		for _, next := range current.Links {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}