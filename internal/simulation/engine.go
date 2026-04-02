// internal/simulation/engine.go
package simulation

import (
	"fmt"
	"strings"

	"lem-in/internal/domain"
)

// Ant represents an ant in the simulation
type Ant struct {
	ID       int
	Path     []*domain.Room // Path assigned to the ant
	Position int            // Current index in Path
}

// Simulation holds the state of the simulation
type Simulation struct {
	Ants         []*Ant
	RoomOccupied map[string]*Ant
	EndRoom      *domain.Room
}

// NewSimulation initializes a Simulation with given ants and end room
func NewSimulation(ants []*Ant, endRoom *domain.Room) *Simulation {
	return &Simulation{
		Ants:         ants,
		EndRoom:      endRoom,
		RoomOccupied: make(map[string]*Ant),
	}
}

// Run executes the turn-based simulation and prints ant movements
func (s *Simulation) Run() {
	totalAnts := len(s.Ants)
	finished := 0
	turn := 0

	for finished < totalAnts {
		turnMoves := []string{}

		for _, ant := range s.Ants {
			if ant.Position == len(ant.Path)-1 {
				// Ant already at end
				continue
			}

			nextPos := ant.Position + 1
			nextRoom := ant.Path[nextPos]

			// Check if next room is free, or is end room
			_, occupied := s.RoomOccupied[nextRoom.Name]
			if !occupied || nextRoom == s.EndRoom {
				// Free current room if not start
				if ant.Position > 0 {
					currRoom := ant.Path[ant.Position]
					delete(s.RoomOccupied, currRoom.Name)
				}

				// Occupy next room if not end
				if nextRoom != s.EndRoom {
					s.RoomOccupied[nextRoom.Name] = ant
				}

				// Move ant
				ant.Position = nextPos
				turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", ant.ID, nextRoom.Name))

				// Check if ant reached end
				if nextRoom == s.EndRoom {
					finished++
				}
			}
		}

		// Print all moves of this turn
		if len(turnMoves) > 0 {
			fmt.Println(strings.Join(turnMoves, " "))
		}
		turn++
	}
}