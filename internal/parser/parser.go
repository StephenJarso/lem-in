// alfonce responsibilty
/*READ file
 */
package parser

import (
	"bufio"
	"errors"
	// "fmt"
	"os"
	"strings"
	"strconv"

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

	graph, ants,err = Parse(res)
	return graph,ants, err
}

func Parse(result []string) (domain.Graph, []domain.Ant,error) {
graph := domain.Graph{
	Rooms: make(map[string]*domain.Room),
}
 var ants []domain.Ant

 //get number of ants
 antCount, err := GetAnts(result)
 if err != nil {
	return graph,ants,errors.New("failed to get ants")
 }

 //create ants
 for i := 1; i <= antCount ; i++ {
	ants = append(ants, domain.Ant{
		ID: i,
		Position: nil,
		PathIdx: 0,
	})
 }

 for i := 0; i < len(result); i++ {
	arg := result[i]

	//handle start/end
	if strings.HasPrefix(arg, "##") {
		if i == len(result)-1 {
			return graph,ants, errors.New("missing start or end")
		}

		nextArg := result[i+1]
		fields := strings.Fields(nextArg)

		if len(fields) != 3 {
			return graph, ants, errors.New("invalid room format after command")
		}

		name := fields[0]
		x,_ := strconv.Atoi(fields[1])
		y,_ :=strconv.Atoi(fields[2])

        room := &domain.Room{
			Name: name,
			X: x,
			Y: y,
		}

		graph.Rooms[name] = room

		switch arg {
		case "##start":
			graph.Start = room
		case "##end":
			graph.End = room
		}
		i++ //skip next line
		continue
	}
	fields := strings.Fields(arg)

	//room
	if len(fields) == 3 {
		name := fields[0]
		x, err1 := strconv.Atoi(fields[1])
		y, err2 := strconv.Atoi(fields[2])

		if err1 != nil || err2 != nil {
			continue
			//TODO: implement the error
		}

		//checker to avoid overwriting existing rooms
		if _, exists := graph.Rooms[name]; !exists {
			graph.Rooms[name] = &domain.Room{
				Name: name,
				X: x,
				Y: y,
			}
		}
	}else if strings.Contains(arg, "-") {
		parts := strings.Split(arg, "-")
		if len(parts) != 2 {
			continue
		}

		aName := parts[0]
		bName := parts[1]

		a, okA := graph.Rooms[aName]
		b, okB := graph.Rooms[bName]

		//only link if both rooms exist
		if !okA || !okB  {
			continue
		}

		//bidirectional linking
		a.Links = append(a.Links, b)
		b.Links = append(b.Links, a)
	}
 }

 //validate 
 if graph.Start == nil || graph.End == nil {
	return graph, ants, errors.New("missing start or end room")
 }
 
 return graph, ants, nil
}

func GetAnts(res []string) (int, error){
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
//TODO: WHERE IS GET ROOMS USED?
//find the number of rooms
// func GetRoom(room []string) (string, error) {
// 	if len(room) != 3 {
// 		return "", errors.New("not a room")
// 	}

// 	_,err :=strconv.Atoi(room[1])
// 	if err != nil {
// 		return "", errors.New("not a room")
// 	}

// 	_,err = strconv.Atoi(room[2])
// 	if err != nil {
//       return "", errors.New("not a room")
// 	}

// 	return room[0], nil
// }


// func GetPath(path string) ([2]string, error) {
// 	t := strings.Split(path, "-")
// 	if len(t) != 2 { // Check the length of the split result, not the original string
//       return [2]string{}, errors.New("not a path")
// 	}
// 	return [2]string{t[0], t[1]}, nil
// }