package solver
//solve to find the paths from start to end using breadth first search
//links expects a map of room names to slices of neighboring room names

func FindShortestPath(start, end string, links map[string][]string, used map[string]bool) []string {
	queue := [][]string{{start}}
	visited := map[string]bool {start:true}

	for len(queue) > 0 {
		//pop the first path of the queue
		path := queue[0]
		queue = queue[1:] //Remove the path from the queue help eliminate processing already processed rooms

		currentRoom := path[len(path)-1] // the last room in the path

		//If you find the end return the full path
		if currentRoom == end {
			return path
		}

		//checking all neighbors
		for _, neighbor := range  links[currentRoom] {
			if !visited[neighbor] && (!used[neighbor] || neighbor == end){
				visited[neighbor] = true
				newPath := make([]string, len(path))
				copy(newPath, path)
				newPath = append(newPath, neighbor)
				
				queue = append(queue, newPath)
			}
		}
	}
	return nil
} 