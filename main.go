package main

import (
	"fmt"
	"os"

	functions "lem/functions"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR:'go run main.go <File name>' :")
		return
	}

	filePath := os.Args[1]
	lines, err := functions.ReadFile(filePath)
	if err != nil {
		fmt.Println("ERROR: File not found")
		return
	}

	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()

	graph := functions.Graph{Rooms: make(map[string]*functions.Room)}
	err = functions.ParseInput(lines, &graph)
	if err != nil {
		fmt.Println("ERROR: invalid data format, " + err.Error())
		return
	}
	paths := functions.FindAllPaths(&graph)
	functions.FarmSimulation(&graph, paths)
}
