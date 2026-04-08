// alfonce responsibilty
/*READ file
 */
package parser

import (
	"bufio"
	"errors"

	// "fmt"
	"os"
	"strconv"
	"strings"

	"lem-in/internal/domain"
)

// get txt file name
func GetFiles(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("invalid input")
	}

	arg := args[0]
	if !strings.HasSuffix(arg, ".txt") {
		return "", errors.New("input file must end with .txt")
	}

	return arg, nil
}

// determine start and end
func FillNest(filename string) (domain.Graph, []domain.Ant, error) {
	var graph domain.Graph
	var ants []domain.Ant
	file, err := os.Open(filename)
	if err != nil {
		return graph, ants, errors.New("failed to open file")
	}
	defer file.Close()

	res := []string{} // create container for storing info recieved from scanned file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// fmt.Println(line)
		if len(line) == 0 {
			continue
		}

		if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##") {
			continue
		}
		res = append(res, line)
	}

	graph, ants, err = Parse(res)
	return graph, ants, err
}

func Parse(result []string) (domain.Graph, []domain.Ant, error) {
	graph := domain.Graph{
		Rooms: make(map[string]*domain.Room),
	}
	var ants []domain.Ant

	// get number of ants
	antCount, err := GetAnts(result)
	if err != nil {
		return graph, ants, errors.New("failed to get ants")
	}
	if antCount <= 0 {
		return graph, ants, errors.New("invalid data format")
	}
	// create ants
	for i := 1; i <= antCount; i++ {
		ants = append(ants, domain.Ant{
			ID:       i,
			Position: nil,
			PathIdx:  0,
		})
	}

	for i := 0; i < len(result); i++ {
		arg := result[i]

		// handle start/end
		if strings.HasPrefix(arg, "##") {
			if i == len(result)-1 {
				return graph, ants, errors.New("missing start or end")
			}

			nextArg := result[i+1]
			fields := strings.Fields(nextArg)

			if len(fields) != 3 {
				return graph, ants, errors.New("invalid room format after command")
			}

			name := fields[0]
			x, err1 := strconv.Atoi(fields[1])
			y, err2 := strconv.Atoi(fields[2])

			if err1 != nil || err2 != nil {
				return graph, ants, errors.New("invalid coordinates; must be integers")
			}
			room := &domain.Room{
				Name: name,
				X:    x,
				Y:    y,
			}

			graph.Rooms[name] = room

			switch arg {
			case "##start":
				graph.Start = room
			case "##end":
				graph.End = room
			}
			i++ // skip next line
			continue
		}
		fields := strings.Fields(arg)

		// room
		if len(fields) == 3 {
			name := fields[0]
			x, err1 := strconv.Atoi(fields[1])
			y, err2 := strconv.Atoi(fields[2])

			if err1 != nil || err2 != nil {
				return graph, ants, errors.New("invalid coordinates; must be integers")
			}

			// checker to avoid overwriting existing rooms
			if _, exists := graph.Rooms[name]; !exists {
				graph.Rooms[name] = &domain.Room{
					Name: name,
					X:    x,
					Y:    y,
				}
			}
		} else if strings.Contains(arg, "-") {
			parts := strings.Split(arg, "-")
			if len(parts) != 2 {
				continue
			}

			aName := parts[0]
			bName := parts[1]

			a, okA := graph.Rooms[aName]
			b, okB := graph.Rooms[bName]
			seenLinks := make(map[string]bool)

			if seenLinks[aName] || seenLinks[bName] {
				return graph, ants, errors.New("invalid data format")
			}
			seenLinks[aName] = true
			// only link if both rooms exist
			if !okA || !okB {
				return graph, ants, errors.New("invalid data format")
			}
			if aName == bName {
				return graph, ants, errors.New("invalid data format")
			}
			// bidirectional linking
			a.Links = append(a.Links, b)
			b.Links = append(b.Links, a)
		}
	}

	// validate
	if graph.Start == nil || graph.End == nil {
		return graph, ants, errors.New("missing start or end room")
	}

	return graph, ants, nil
}

func GetAnts(res []string) (int, error) {
	for i, arg := range res {
		// a := strings.Fields(arg)
		if i == 0 {
			count, err := strconv.Atoi(arg)
			if err != nil {
				return 0, errors.New("invalid count")
			}
			return count, nil
		}
	}
	return 0, errors.New("no ants found")
}
