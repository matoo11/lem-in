package functions

import (
	"fmt"
	"sort"
	"strings"
)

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
func FarmSimulation(graph *Graph, paths [][]string) {
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	isDone := false
	var simulationsteps []string

	for step := 0; !isDone && step < 12; step++ {
		isDone = true
		turn := ""
		usedPaths := map[string]bool{}

		for _, ant := range graph.Ants {
			if ant.Done || ant.Room == graph.End {
				ant.Done = true
				continue
			}

			nextRoom := getNextRoom(ant.Room, paths, usedPaths, graph)
			if nextRoom != "" {
				if turn != "" {
					turn += " "
				}
				turn += fmt.Sprintf("L%d-%s", ant.ID+1, nextRoom)
				usedPaths[ant.Room+"-"+nextRoom] = true
				ant.Room = nextRoom
				isDone = false
			}
		}

		if turn != "" {
			simulationsteps = append(simulationsteps, turn)
		}
	}

	for _, f := range simulationsteps {
		fmt.Println(f)
	}
}

func getNextRoom(current string, paths [][]string, usedPaths map[string]bool, graph *Graph) string {
	for _, path := range paths {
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
	RemoveBadPath(graph, &allPaths)
	// fmt.Println(allPaths)
	return allPaths
}

func dfs(graph *Graph, current string, path []string, visited map[string]bool, allPaths *[][]string) {
	visited[current] = true
	newPath := append(path, current)

	if current == graph.End {
		*allPaths = append(*allPaths, newPath)
	} else {
		for _, next := range graph.Rooms[current].Links {
			if !visited[next] {
				dfs(graph, next, newPath, visited, allPaths)
			}
		}
	}
	visited[current] = false
}
