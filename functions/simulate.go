package functions

import (
	"fmt"
)

func FarmSimulation(graph *Graph, paths [][]string) {
	isDone := false
	var turns []string
	for !isDone {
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
			turns = append(turns, turn)
		}
	}
	for _, turn := range turns {
		fmt.Println(turn)
	}
}

func getNextRoom(current string, paths [][]string, usedPaths map[string]bool, graph *Graph) string {
	for _, path := range paths {
		for i, room := range path {
			if room == current && i+1 < len(path) {
				nextRoom := path[i+1]
				if (nextRoom == graph.End || isRoomFree(nextRoom, graph)) && !pathUsed(current, nextRoom, usedPaths) {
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
	return allPaths
}

func dfs(graph *Graph, current string, path []string, visited map[string]bool, allPaths *[][]string) {
	visited[current] = true
	path = append(path, current)
	if current == graph.End {
		newPath := make([]string, len(path))
		for i := range path {
			newPath[i] = path[i]
		}
		*allPaths = append(*allPaths, newPath)
	} else {
		for _, next := range graph.Rooms[current].Links {
			if !visited[next] {
				dfs(graph, next, path, visited, allPaths)
			}
		}
	}
	visited[current] = false
}
