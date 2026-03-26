package solver
//solve to find the paths from start to end using breadth first search

func findShortestPath(start, end string, links map[string] []string) []string {
	queue := [][]string{{start}}
	visited := map[string]bool {start:true}

	for len(queue) > 0 {
		//pop the first path of the queue
		path := queue[0]
		queue := queue[1:] //help the bfs to avoid processing already processed rooms

		currentRoom := path[len(path)-1]

		//If you find the end return the full path
		if currentRoom == end {
			return path
		}

		//checking all neighbors
		for _, neighbor := range  links[currentRoom] {
			if !visited[neighbor] {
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