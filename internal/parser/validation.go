package parser

import (
	"fmt"
	"lem-in/internal/domain"
)

//validate graph
func ValidateGraph(g domain.Graph, ants int) error {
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