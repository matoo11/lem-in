package functions

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if scanner.Text() == "" {
			fmt.Println("invalid input format")
			os.Exit(0)
		}
		lines = append(lines, scanner.Text())

	}
	return lines, scanner.Err()
}

func ParseInput(lines []string, graph *Graph) error {
	for i, line := range lines {
		if line[0] == '#' {
			if !containsNumber(line) {
				fmt.Println("invalid start or end format")
				os.Exit(0)
			}
			continue
		}

		if isNumeric(line) {
			err := newAnt(line, graph)
			if err != nil {
				return fmt.Errorf("line %d: %v", i+1, err)
			}
			continue
		}

		if strings.Contains(line, "-") {
			err := NewLinks(line, graph)
			if err != nil {
				return fmt.Errorf("line %d: %v", i+1, err)
			}
			continue
		}

		if strings.Contains(line, " ") {
			err := NewRoom(line, lines, i, graph)
			if err != nil {
				return fmt.Errorf("line %d: %v", i+1, err)
			}
			continue
		}

		return fmt.Errorf("invalid line %d", i+1)
	}
	return nil
}

func NewRoom(line string, lines []string, index int, graph *Graph) error {
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return fmt.Errorf("room format is incorrect")
	}

	ID := parts[0]

	isStart := index > 0 && lines[index-1] == "##start"
	isEnd := index > 0 && lines[index-1] == "##end"

	if graph.Rooms[ID] != nil {
		return fmt.Errorf("room %s already exists", ID)
	}

	room := &Room{roomID: ID}
	graph.Rooms[ID] = room

	if isStart {
		if graph.Start != "" {
			return fmt.Errorf("a start room already exists")
		}
		graph.Start = ID
		for i := range graph.Ants {
			graph.Ants[i].Room = ID
		}
	}

	if isEnd {
		if graph.End != "" {
			return fmt.Errorf("an end room already exists")
		}
		graph.End = ID
	}
	state := validateRoomname(line)
	if !state {
		fmt.Println("the room cant start with letter L")
		os.Exit(0)
	}
	return nil
}
func NewLinks(line string, graph *Graph) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return fmt.Errorf("link format is wrong")
	}
	room1, room2 := parts[0], parts[1]

	r1, exists1 := graph.Rooms[room1]
	r2, exists2 := graph.Rooms[room2]
	if !exists1 || !exists2 {
		return fmt.Errorf("one or both rooms do not exist")
	}

	r1.Links = append(r1.Links, room2)
	r2.Links = append(r2.Links, room1)
	return nil
}

func newAnt(line string, graph *Graph) error {
	numAnts, err := strconv.Atoi(line)
	if err != nil || numAnts <= 0 {
		return fmt.Errorf("number of ants is wrong")
	}
	for i := 0; i < numAnts; i++ {
		graph.Ants = append(graph.Ants, &Ant{ID: i})
	}
	return nil
}

func isNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func validateRoomname(name string) bool {
	if len(name) > 0 && (name[0] == 'L' || name[0] == 'l') {
		return false
	}
	return true
}

func containsNumber(s string) bool {
	for _, ch := range s {
		if ch>rune('0')&&ch<rune('9') {
			return false // Return false if any character is a digit
		}
	}
	return true 
}
