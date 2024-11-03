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
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func ParseInput(lines []string, graph *Graph) error {
	for i, line := range lines {
		if line[0] == '#' {
			continue
		}
		if isNumeric(line) {
			if err := initializeAnts(line, graph); err != nil {
				return fmt.Errorf("line %d: %v", i, err)
			}
		} else if strings.Contains(line, "-") {
			if err := addLink(line, graph); err != nil {
				return fmt.Errorf("line %d: %v", i, err)
			}
		} else if strings.Contains(line, " ") {
			if err := addRoom(line, lines, i, graph); err != nil {
				return fmt.Errorf("line %d: %v", i, err)
			}
		} else {
			return fmt.Errorf("invalid line %d", i)
		}
	}
	return nil
}

func isNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
