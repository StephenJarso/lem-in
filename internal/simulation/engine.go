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
func (s *Simulation) canLeaveStart(ant *Ant) bool {
	for _, other := range s.Ants {
		if other.ID < ant.ID && other.Position == 0 {
			return false
		}
	}
	return true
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

	for finished < totalAnts {
		turnMoves := []string{}

		for _, ant := range s.Ants {
			// Already finished
			if ant.Position == len(ant.Path)-1 {
				continue
			}

			// Enforce strict release order from start
			if ant.Position == 0 && !s.canLeaveStart(ant) {
				continue
			}

			nextRoom := ant.Path[ant.Position+1]

			// Room occupancy check (end is always allowed)
			if _, occupied := s.RoomOccupied[nextRoom.Name]; occupied && nextRoom != s.EndRoom {
				continue
			}

			// Free current room (except start)
			if ant.Position > 0 {
				curr := ant.Path[ant.Position]
				delete(s.RoomOccupied, curr.Name)
			}

			// Occupy next room (except end)
			if nextRoom != s.EndRoom {
				s.RoomOccupied[nextRoom.Name] = ant
			}

			// Move ant
			ant.Position++
			turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", ant.ID, nextRoom.Name))

			if nextRoom == s.EndRoom {
				finished++
			}
		}

		if len(turnMoves) > 0 {
			fmt.Println(strings.Join(turnMoves, " "))
		}
	}
}