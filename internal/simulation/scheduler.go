package simulation
import(
	"lem-in/internal/domain"
	"lem-in/internal/solver"
)

func BuildAntsFromDistribution(
	distribution []solver.PathInfo,
	rooms map[string]*domain.Room,
) []*Ant {
	ants := []*Ant{}
	antID := 1

	for _, p := range distribution {
		// convert room names to room pointers
		path := []*domain.Room{}
		for _, name := range p.Steps {
			room, ok := rooms[name]
			if !ok {
				panic("invalid room in path: " + name)
			}
			path = append(path, room)
		}

		// create ants for this path
		for i := 0; i < p.AntCount; i++ {
			ants = append(ants, &Ant{
				ID:       antID,
				Path:     path,
				Position: 0,
			})
			antID++
		}
	}

	return ants
}