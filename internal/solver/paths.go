package solver

import "strings"

func GetBestPathSet(ants int, start, end string, links map[string][]string) [][]string {
	cap := make(map[string]map[string]int)
	flow := make(map[string]map[string]int)

	addEdge := func(u, v string) {
		if cap[u] == nil { cap[u] = make(map[string]int) }
		cap[u][v] = 1
	}

	// 1. Node splitting: create _In and _Out for capacity 1 rule
	for u, neighbors := range links {
		if u != start && u != end { addEdge(u+"_In", u+"_Out") }
		
		uOut := u
		if u != start && u != end { uOut = u + "_Out" }
		
		for _, v := range neighbors {
			vIn := v
			if v != start && v != end { vIn = v + "_In" }
			addEdge(uOut, vIn)
		}
	}

	var bestPaths [][]string
	bestTurns := 999999

	for {
		// 2. Simple BFS to find paths (allows moving backward against flow)
		parent := make(map[string]string)
		queue := []string{start}
		visited := map[string]bool{start: true}

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			if curr == end { break }

			// Check forward capacity
			for next, c := range cap[curr] {
				f := 0; if flow[curr] != nil { f = flow[curr][next] }
				if c - f > 0 && !visited[next] {
					visited[next], parent[next] = true, curr
					queue = append(queue, next)
				}
			}
			// Check reverse flow (the key to untangling!)
			for next, edges := range flow {
				if edges[curr] > 0 && !visited[next] {
					visited[next], parent[next] = true, curr
					queue = append(queue, next)
				}
			}
		}

		if !visited[end] { break }

		// 3. Augment flow and cancel overlaps
		curr := end
		for curr != start {
			p := parent[curr]
			if flow[p] == nil { flow[p] = make(map[string]int) }
			if flow[curr] == nil { flow[curr] = make(map[string]int) }

			if flow[curr][p] > 0 {
				flow[curr][p]-- // Go backwards -> cancel flow!
			} else {
				flow[p][curr]++ // Go forwards -> add flow
			}
			curr = p
		}

		// 4. Extract neat paths & calculate total turns
		currentPaths := extractPathsFromFlow(start, end, flow)
		dist := DistributedAnts(ants, currentPaths)
		
		maxTurns := 0
		for _, info := range dist {
			if info.AntCount > 0 {
				turns := (len(info.Steps) - 1) + info.AntCount - 1
				if turns > maxTurns { maxTurns = turns }
			}
		}

		// 5. Keep the set that takes the fewest turns
		if maxTurns < bestTurns {
			bestTurns = maxTurns
			bestPaths = currentPaths
		}
	}

	if len(bestPaths) == 0 {
		return [][]string{FindShortestPath(start, end, links, make(map[string]bool))}
	}
	return bestPaths
}

func extractPathsFromFlow(start, end string, originalFlow map[string]map[string]int) [][]string {
	// Copy flow so we can destructively pull paths out
	flow := make(map[string]map[string]int)
	for u, edges := range originalFlow {
		flow[u] = make(map[string]int)
		for v, f := range edges { flow[u][v] = f }
	}

	var paths [][]string
	for {
		movedOut := false
		for firstStep, f := range flow[start] {
			if f > 0 {
				movedOut = true
				flow[start][firstStep]--
				
				path := []string{start}
				curr := firstStep
				for curr != end {
					if strings.HasSuffix(curr, "_In") {
						name := strings.TrimSuffix(curr, "_In")
						if name != start && name != end { path = append(path, name) }
					}
					
					for next, f2 := range flow[curr] {
						if f2 > 0 {
							flow[curr][next]--
							curr = next
							break
						}
					}
				}
				paths = append(paths, append(path, end))
			}
		}
		if !movedOut { break }
	}
	return paths
}