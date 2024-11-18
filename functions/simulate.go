package functions

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// if ant.Done || ant.Room == graph.End {
// 	ant.Done = true
// 	continue
// }

// nextRoom := getNextRoom(ant.Room, paths, usedPaths, graph)
// if nextRoom != "" {
// 	if turn != "" {
// 		turn += " "
// 	}
// 	turn += fmt.Sprintf("L%d-%s", ant.ID+1, nextRoom)
// 	usedPaths[ant.Room+"-"+nextRoom] = true
// 	ant.Room = nextRoom
// 	isDone = false
// }

func RemoveBadPath(graph *Graph, pathh *[][]string) {
	path := *pathh
	end := graph.End
	var newPath [][]string
	for _, f := range path {
		for _, j := range f {
			if strings.Contains(j, end) {
				newPath = append(newPath, f)
				break
			}
		}
	}

	*pathh = newPath
}

func RemoveConflictedPaths(paths [][]string) [][]string {
	// Sort paths by length (shortest first)
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	// Set to keep track of used intermediate nodes
	usedNodes := make(map[string]bool)
	var result [][]string

	for _, path := range paths {
		conflict := false
		intermediateNodes := path[1 : len(path)-1] // Exclude start and end nodes

		for _, node := range intermediateNodes {
			if usedNodes[node] {
				conflict = true
				break
			}
		}

		if !conflict {
			result = append(result, path)
			// Mark intermediate nodes as used
			for _, node := range intermediateNodes {
				usedNodes[node] = true
			}
		}
	}

	return result
}


func FarmSimulation(graph *Graph, paths [][]string) {
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})
	paths = RemoveConflictedPaths(paths)
	fmt.Println(paths)
	isDone := false
	var simulationsteps []string

	//assign a path to each ant before moving
	pathAnts := make(map[string]int)
	for _, f := range paths {
		pathKey := strings.Join(f, " ")
		pathAnts[pathKey] = 0
	}
	for _, ant := range graph.Ants {
		if ant.Path != nil {
			continue
		}
		ant.Path = FindBestPath(ant, pathAnts, paths)
		pathKey := strings.Join(ant.Path, " ")
		pathAnts[pathKey] += 1
		// fmt.Println(ant.ID+1, ant.Path)

	}
	counter := 1
	for !isDone {
		isDone = false
		turn := ""
		usedPaths := map[string]bool{}
		for _, ant := range graph.Ants {

			if ant.Done || ant.Room == graph.End {
				ant.Done = true
				continue
			}
			nextRoom := getNextRoom(ant.Room, ant.Path, usedPaths, graph)
			if nextRoom != "" {
				if ant.Name == 0 {
					ant.Name = counter
					counter++
				}
				turn += fmt.Sprintf("L%d-%s", ant.Name, nextRoom)
				turn += " "
				usedPaths[ant.Room+"-"+nextRoom] = true
				ant.Room = nextRoom
			}
			// if turn != "" {
			// 	turn += " "
			// }
		}
		if turn != "" {
			turnn := strings.Split(turn, " ")
			sort.Slice(turnn, func(i, j int) bool {
				indexI := strings.Index(turnn[i], "-")
				indexJ := strings.Index(turnn[j], "-")
				if indexI == -1 || indexJ == -1 {
					return false
				}
				id1, err1 := strconv.Atoi(turnn[i][1:indexI])
				id2, err2 := strconv.Atoi(turnn[j][1:indexJ])

				if err1 != nil || err2 != nil {
					return false
				}

				return id1 < id2
			})
			turn = strings.Join(turnn, " ")
			simulationsteps = append(simulationsteps, turn)

		}
		if Finished(graph.Ants) {
			isDone = true
		}

	}

	for _, f := range simulationsteps {
		fmt.Println(f)
	}
}

func Finished(ants []*Ant) bool {
	for _, value := range ants {
		if !value.Done {
			return false
		}
	}
	return true
}
func FindBestPath(ant *Ant, pathAnts map[string]int, paths [][]string) []string {
	// pathKey := strings.Join(path, " ")
	// fmt.Println(pathAnts["0 1 2 3"])
	var length []int
	counter := 0
	for j, f := range pathAnts {
		if counter >= len(paths) {
			break
		}
		i := strings.Split(j, " ")
		length = append(length, len(i)+f)
		// fmt.Println(counter)
		counter++

	}
	sort.Ints(length)
	// fmt.Println(length)
	ansInt := length[0]
	// fmt.Println(ansInt)
	var ans []string
	counter = 0
	for j, f := range pathAnts {
		if counter >= len(paths) {
			break
		}
		i := strings.Split(j, " ")
		if ansInt == len(i)+f {
			ans = i
			break
		}
		counter++
	}
	// fmt.Println(ans)
	// answer := strings.Split(ans, " ")
	// fmt.Println(answer)
	return ans
}

func getNextRoom(current string, path []string, usedPaths map[string]bool, graph *Graph) string {

	for i, room := range path {
		if room == current && i+1 < len(path) {
			nextRoom := path[i+1]
			if nextRoom == graph.End && !pathUsed(current, nextRoom, usedPaths) {
				return nextRoom
			}
			if isRoomFree(nextRoom, graph) && !pathUsed(current, nextRoom, usedPaths) {
				return nextRoom
			}
		}
	}

	return ""
}

func isRoomFree(name string, graph *Graph) bool {
	for _, ant := range graph.Ants {
		if ant.Room == name {
			return false
		}
	}
	return true
}

func pathUsed(current, next string, usedPaths map[string]bool) bool {
	return usedPaths[current+"-"+next]
}

func FindAllPaths(graph *Graph) [][]string {
	var allPaths [][]string
	visited := make(map[string]bool)
	dfs(graph, graph.Start, []string{}, visited, &allPaths)
	fmt.Println(allPaths)
	RemoveBadPath(graph, &allPaths)
	return allPaths
}

func dfs(graph *Graph, current string, path []string, visited map[string]bool, allPaths *[][]string) {
	// Mark the current node as visited
	visited[current] = true
	// Append the current node to the path
	path = append(path, current)

	// If we have reached the end, add the path to the list of all paths
	if current == graph.End {
		// Create a copy of the path and add it to allPaths
		pathCopy := make([]string, len(path))
		copy(pathCopy, path)
		*allPaths = append(*allPaths, pathCopy)
	} else {
		// Recurse for all connected rooms (neighbors)
		for _, next := range graph.Rooms[current].Links {
			if !visited[next] {
				dfs(graph, next, path, visited, allPaths)
			}
		}
	}

	// Backtrack: Unmark the current node as visited
	visited[current] = false
}
