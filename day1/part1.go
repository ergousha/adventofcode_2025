package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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
	zeroCount := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		direction := line[0]
		distance, _ := strconv.Atoi(line[1:])

		switch direction {
		case 'R':
			currentPos = (currentPos + distance) % dialSize
		case 'L':
			remainder := (currentPos - distance) % dialSize
			if remainder < 0 {
				currentPos = remainder + dialSize
			} else {
				currentPos = remainder
			}
		}

		if currentPos == 0 {
			zeroCount++
		}
	}

	fmt.Printf("Times dial ended at 0: %d\n", zeroCount)
}
