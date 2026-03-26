package domain
type Graph struct {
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

// AddLink

