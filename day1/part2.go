package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func floorDiv(a, b int) int {
	if a >= 0 {
		return a / b
	}
	return (a - b + 1) / b
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening input.txt: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	const dialSize = 100
	currentPos := 50
	totalZeros := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		direction := line[0]
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Printf("Error parsing line '%s': %v\n", line, err)
			continue
		}

		if direction == 'R' {
			start := currentPos
			end := currentPos + distance

			count := floorDiv(end, dialSize) - floorDiv(start, dialSize)
			totalZeros += count

			currentPos = end % dialSize

		} else if direction == 'L' {
			rangeEnd := currentPos - 1
			rangeStart := currentPos - distance - 1

			count := floorDiv(rangeEnd, dialSize) - floorDiv(rangeStart, dialSize)
			totalZeros += count

			rem := (currentPos - distance) % dialSize
			if rem < 0 {
				currentPos = rem + dialSize
			} else {
				currentPos = rem
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading input: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total zero clicks: %d\n", totalZeros)
}
