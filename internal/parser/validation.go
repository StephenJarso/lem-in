package parser

import (
	"fmt"

	"lem-in/internal/domain"
)

// validate graph
func ValidateGraph(g *domain.Graph, ants int) error {
	if ants <= 0 {
		return fmt.Errorf("error: Invalid number of ants")
	}

	if g.Start == nil {
		return fmt.Errorf("error: no start room")
	}

	if g.End == nil {
		return fmt.Errorf("error: No end room")
	}

	if len(g.Rooms) == 0 {
		return fmt.Errorf("error: No rooms")
	}
	return nil
}

// ensure no duplicates
func ValidateCoordinates(g *domain.Graph) error {
	pos := make(map[string]bool)

	for _, r := range g.Rooms {
		key := fmt.Sprintf("%d,%d", r.X, r.Y)

		if pos[key] {
			return fmt.Errorf("error: Duplicate coordinates")
		}
		pos[key] = true
	}
	return nil
}

// validate connectivity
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

func ValidateRoomNames(g *domain.Graph) error {
	seen := make(map[string]bool)
	for name := range g.Rooms {
		if seen[name] {
			return fmt.Errorf("invalid data format")
		}
		seen[name] = true
	}
	return nil
}
func ValidateNoSelfLinks(g *domain.Graph) error {
	for _, r := range g.Rooms {
		for _, link := range r.Links {
			if r == link {
				return fmt.Errorf("invalid data format")
			}
		}
	}
	return nil
}
func ValidateNoDuplicateLinks(g *domain.Graph) error {
	seen := make(map[string]bool)
	for _, r := range g.Rooms {
		for _, l := range r.Links {
			key1 := r.Name + "-" + l.Name
			key2 := l.Name + "-" + r.Name
			if seen[key1] || seen[key2] {
				return fmt.Errorf("invalid data format")
			}
			seen[key1] = true
		}
	}
	return nil
}
func ValidateConnectivity(g *domain.Graph) error {
	if !HasPath(g) {
		return fmt.Errorf("invalid data format")
	}
	return nil
}
func ValidateAll(g *domain.Graph, ants int) error {
	if ValidateGraph(g, ants) != nil {
		return fmt.Errorf("invalid data format")
	}
	if ValidateCoordinates(g) != nil {
		return fmt.Errorf("invalid data format")
	}
	if ValidateRoomNames(g) != nil {
		return fmt.Errorf("invalid data format")
	}
	if ValidateNoSelfLinks(g) != nil {
		return fmt.Errorf("invalid data format")
	}
	if ValidateNoDuplicateLinks(g) != nil {
		return fmt.Errorf("invalid data format")
	}
	if !HasPath(g) {
		return fmt.Errorf("invalid data format")
	}
	return nil
}