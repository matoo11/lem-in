package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	ID   int
	X, Y int
	Type string // start,end,normal  
}
// Start Room: This is the room where the ants begin their journey. It has special significance in the simulation because it marks the entry point for the ants.

// End Room: This is the destination where the ants are supposed to reach. Like the start room, it plays a crucial role in defining the end point of the simulation.

// Normal Room: These are the regular rooms in the ant farm. They are neither the starting point nor the endpoint but serve as the intermediate rooms through which the ants will navigate. The distinction allows you to handle normal rooms differently if needed, such as calculating paths or determining valid movements.

type Tunnel struct {
	Room1ID, Room2ID int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <filename>")
		return
	}
	fileName := os.Args[1]

	antCount, rooms, tunnels, startRoom, endRoom, err := ParseFile(fileName)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	
}

func ParseFile(fileName string) (int, []*Room, []Tunnel, *Room, *Room, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("could not open file: %v", err)
	}
	defer file.Close()

	var antCount int
	var rooms []*Room
	var tunnels []Tunnel
	var startRoom, endRoom *Room

	scanner := bufio.NewScanner(file)
	readingRooms := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if antCount == 0 {
			var err error
			antCount, err = strconv.Atoi(line)
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("invalid ant count: %v", err)
			}
			continue
		}

		if line == "##start" {
			if startRoom != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("duplicate start room definition")
			}
			continue
		}

		if line == "##end" {
			if endRoom != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("duplicate end room definition")
			}
			continue
		}

		if startRoom == nil  {
			readingRooms = true
		}
		if endRoom == nil  {
			readingRooms = true
		}

		if readingRooms {
			parts := strings.Fields(line)
			if len(parts) == 3 {
				id, err := strconv.Atoi(parts[0])
				if err != nil {
					return 0, nil, nil, nil, nil, fmt.Errorf("invalid room ID: %v", err)
				}
				x, err := strconv.Atoi(parts[1])
				if err != nil {
					return 0, nil, nil, nil, nil, fmt.Errorf("invalid room X coordinate: %v", err)
				}
				y, err := strconv.Atoi(parts[2])
				if err != nil {
					return 0, nil, nil, nil, nil, fmt.Errorf("invalid room Y coordinate: %v", err)
				}

				if startRoom == nil {
					startRoom = &Room{ID: id, X: x, Y: y, Type: "start"}
				} else if endRoom == nil {
					endRoom = &Room{ID: id, X: x, Y: y, Type: "end"}
				} else {
					rooms = append(rooms, &Room{ID: id, X: x, Y: y, Type: "normal"})
				}
				continue
			}
		}

		if strings.Contains(line, "-") {
			tunnelParts := strings.Split(line, "-")
			if len(tunnelParts) != 2 {
				return 0, nil, nil, nil, nil, fmt.Errorf("invalid tunnel format: %s", line)
			}
			room1ID, err := strconv.Atoi(tunnelParts[0])
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("invalid room ID in tunnel: %v", err)
			}
			room2ID, err := strconv.Atoi(tunnelParts[1])
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("invalid room ID in tunnel: %v", err)
			}
			tunnels = append(tunnels, Tunnel{Room1ID: room1ID, Room2ID: room2ID})
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("error reading file: %v", err)
	}

	if startRoom == nil || endRoom == nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("start or end room not defined")
	}

	return antCount, rooms, tunnels, startRoom, endRoom, nil
}
