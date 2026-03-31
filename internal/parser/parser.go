// alfonce responsibilty
/*READ file
 */
package parser

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"strconv"

	"lem-in/internal/domain"
)

// get txt file name
func GetFiles(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("Invalid input")
	}

	arg := args[0]
	if !strings.HasSuffix(arg, ".txt") {
		return "", errors.New("Input file must end with .txt")
	}

	return arg, nil
}

// determine start and end
func FillNest(filename string) (domain.Graph, []domain.Ant, error) {
	var graph domain.Graph
	var ants []domain.Ant
	file, err := os.Open(filename)
	if err != nil {
		return graph, ants, errors.New("error from start")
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

	fmt.Println()
	graph, ants,err := Parse(res)
	return graph,ants, err
}

func Parse(result []string) (domain.Graph, []domain.Ant,error) {
graph := domain.Graph{
	Rooms: make(map[string] *domain.Room),
}
 var ants []domain.Ant

 antCount, err := GetAnts(result)
 if err != nil {
	return graph,ants,errors.New("")

 }
}

func GetAnts(res []string) (int, error){
	for _, arg := range res {
		a := strings.Fields(arg)
		if len(a) == 1 {
           count, err := strconv.Atoi(arg)
		   if err != nil {
			continue
		   }else {
			return count, nil
		   }
		}
	}
	return 0, errors.New("no ants found")
}

//find the number of rooms
func GetRoom(room []string) (string, error) {
	if len(room) != 3 {
		return "", errors.New("not a room")
	}

	_,err :=strconv.Atoi(room[1])
	if err != nil {
		return "", errors.New("not a room")
	}

	_,err = strconv.Atoi(room[2])
	if err != nil {
      return "", errors.New("not a room")
	}

	return room[0], nil
}