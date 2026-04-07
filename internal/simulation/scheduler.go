package simulation
import(
	"lem-in/internal/domain"
	"lem-in/internal/solver"
)

func BuildAntsFromDistribution(
	distribution []solver.PathInfo,
	rooms map[string]*domain.Room,
) []*Ant {

	type pathState struct {
		path      []*domain.Room
		remaining int
	}

	// Prepare path states
	paths := []pathState{}
	for _, p := range distribution {
		if p.AntCount == 0 {
			continue
		}
		path := []*domain.Room{}
		for _, name := range p.Steps {
			path = append(path, rooms[name])
		}
		paths = append(paths, pathState{
			path:      path,
			remaining: p.AntCount,
		})
	}

	ants := []*Ant{}
	antID := 1

	// Round-robin assignment
	for {
		assigned := false

		for i := 0; i < len(paths); i++ {
			if paths[i].remaining > 0 {
				ants = append(ants, &Ant{
					ID:       antID,
					Path:     paths[i].path,
					Position: 0,
				})
				antID++
				paths[i].remaining--
				assigned = true
			}
		}

		if !assigned {
			break
		}
	}

	return ants
}