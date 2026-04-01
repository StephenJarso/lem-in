package solver

func GetBestPathSet (start, end string, links map[string][]string) [][]string {
	var pathSet [][]string

	//usedRooms keep track of rooms already assigned to a path
	usedRooms := make(map[string]bool)

	for {
		//Finds the shortest path that doesn't use any usedRooms
		path := FindShortestPath(start, end, links, usedRooms)

		//if no more paths are available stop
		if path == nil {
			break
		}

		pathSet = append(pathSet, path)

		//mark internal rooms as Used Skipping the first and last rooms
		for i := 1; i < len(path)-1; i++ {
			usedRooms[path[i]] = true
		}

	}
	return pathSet

}