package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	ID   string
	X, Y int
	Type string //start ,end, normal
}

type Tunnel struct {
	Room1ID, Room2ID string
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
	roomIDs := make(map[string]struct{})

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if antCount == 0 {
			var err error
			antCount, err = strconv.Atoi(line)
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, invalid number of ants")
			}
			if antCount <= 0 {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, number of ants must be greater than 0")
			}
			continue
		}

		if line == "##start" {
			if startRoom != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, duplicate start room definition")
			}
			continue
		}

		if line == "##end" {
			if endRoom != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, duplicate end room definition")
			}
			continue
		}

		if strings.HasPrefix(line, "##") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 3 {
			id := parts[0]
			x, err := strconv.Atoi(parts[1])
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, invalid room X coordinate")
			}
			y, err := strconv.Atoi(parts[2])
			if err != nil {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, invalid room Y coordinate")
			}

			if startRoom == nil {
				startRoom = &Room{ID: id, X: x, Y: y, Type: "start"}
				roomIDs[id] = struct{}{}
			} else if endRoom == nil {
				endRoom = &Room{ID: id, X: x, Y: y, Type: "end"}
				roomIDs[id] = struct{}{}
			} else {
				if _, exists := roomIDs[id]; exists {
					return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, duplicate room ID %s", id)
				}
				rooms = append(rooms, &Room{ID: id, X: x, Y: y, Type: "normal"})
				roomIDs[id] = struct{}{}
			}
			continue
		}

		if strings.Contains(line, "-") {
			tunnelParts := strings.Split(line, "-")
			if len(tunnelParts) != 2 {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, invalid tunnel format: %s", line)
			}
			room1ID := tunnelParts[0]
			room2ID := tunnelParts[1]

			if _, exists := roomIDs[room1ID]; !exists {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, tunnel references unknown room ID %s", room1ID)
			}
			if _, exists := roomIDs[room2ID]; !exists {
				return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, tunnel references unknown room ID %s", room2ID)
			}
			tunnels = append(tunnels, Tunnel{Room1ID: room1ID, Room2ID: room2ID})
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, error reading file: %v", err)
	}

	if startRoom == nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, no start room found")
	}

	if endRoom == nil {
		return 0, nil, nil, nil, nil, fmt.Errorf("ERROR: invalid data format, no end room found")
	}

	return antCount, rooms, tunnels, startRoom, endRoom, nil
}
