package domain

import (
	"sort"
	"fmt"
)

type Graph struct { //stored as a set of rooms struct
	Rooms map[string]*Room
	Start *Room
	End   *Room
}

//Create a graph
func NewGraph() *Graph {
	return &Graph{
		Rooms: make(map[string]*Room),
	}
}

//AddRoom
func (g *Graph) AddRoom(name string, x, y int) error {
	if _, exists := g.Rooms[name]; exists {
		return fmt.Errorf("duplicate room: %s", name)
	}

	room := &Room{
		Name: name,
		X:    x,
		Y:    y,
	}

	g.Rooms[name] = room
	return nil
}

// Add Link
func (g *Graph) AddLink(a, b string) error {
	roomA, okA := g.Rooms[a]
	roomB, okB := g.Rooms[b]

	if !okA || !okB {
		return fmt.Errorf("invalid link: %s-%s", a, b)
	}

	if roomA == roomB {
		return fmt.Errorf("self link: %s", a)
	}

	roomA.Links = append(roomA.Links, roomB)
	roomB.Links = append(roomB.Links, roomA)

	return nil
}

//Set start
func (g *Graph) SetStart(name string) error {
	room, ok := g.Rooms[name]
	if !ok {
		return fmt.Errorf("start room not found")
	}
	g.Start = room
	return nil
}

//set end
func (g *Graph) SetEnd(name string) error {
	room, ok := g.Rooms[name]
	if !ok {
		return fmt.Errorf("end room not found")
	}
	g.End = room
	return nil
}

func (g Graph) String() string {
	start := "<nil>"
	end := "<nil>"

	if g.Start != nil {
		start = g.Start.Name
	}
	if g.End != nil {
		end = g.End.Name
	}

	roomNames := make([]string, 0, len(g.Rooms))
	for name := range g.Rooms {
		roomNames = append(roomNames, name)
	}
	sort.Strings(roomNames)

	return fmt.Sprintf("Graph{Start:%s, End:%s, Rooms:%v}", start, end, roomNames)
}
