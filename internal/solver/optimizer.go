package solver

// The distribution algorithm
// It decides which paths to send an ant down by comparing the "potential-finish-time" of each path
// Looks at all paths available
// calculate (current ants assigned to the path) + (length of the path)
// Assign the ant to the path where the sum is the smallest
type PathInfo struct {
	Steps    []string
	AntCount int
}

func DistributedAnts(ants int, paths [][]string) []PathInfo {
	distribution := make([]PathInfo, len(paths))

	for i, p := range paths {
		distribution[i] = PathInfo{Steps: p, AntCount: 0}
	}

	for i := 0; i < ants; i++ {
		bestPathIndex := 0
		minScore := len(distribution[0].Steps) + distribution[0].AntCount

		for j := 1; j < len(distribution); j++ {
			score := len(distribution[j].Steps) + distribution[j].AntCount
			if score < minScore {
				minScore = score
				bestPathIndex = j
			}
		}
		distribution[bestPathIndex].AntCount++
	}
	return distribution
}
